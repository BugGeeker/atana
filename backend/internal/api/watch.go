package api

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"atana/internal/model"
	"atana/internal/providers"

	"github.com/fsnotify/fsnotify"
)

const (
	watchDebounce   = 3 * time.Second
	watchMaxDepth   = 6
	watchScanRetry  = 3 * time.Second
	watchScanQueued = "检测到文件变动，等待自动扫描"
)

// watchedLibrary 保存单个媒体库的监听状态。
// dirs 以规范化后的路径作为键，值为实际添加到 fsnotify 的路径。
type watchedLibrary struct {
	id    uint
	root  string
	dirs  map[string]string
	timer *time.Timer
}

// libraryWatcher 监听本地存储媒体库目录的文件变动，防抖后自动触发媒体库扫描。
type libraryWatcher struct {
	s        *Server
	fw       *fsnotify.Watcher
	mu       sync.Mutex
	libs     map[uint]*watchedLibrary
	dirToLib map[string]map[uint]bool
	done     chan struct{}
}

// watchKey 统一路径比较方式，Windows 下路径不区分大小写。
func watchKey(path string) string {
	cleaned := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleaned)
	}
	return cleaned
}

// StartLibraryWatchers 启动媒体库文件变动监听；仅支持本地存储，其他存储类型不受影响。
func (s *Server) StartLibraryWatchers() {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("[atana] 启动媒体库文件监听失败: %v", err)
		return
	}
	w := &libraryWatcher{
		s:        s,
		fw:       fw,
		libs:     map[uint]*watchedLibrary{},
		dirToLib: map[string]map[uint]bool{},
		done:     make(chan struct{}),
	}
	s.libraryWatcher = w
	go w.loop()
	w.RefreshAll()
}

// refreshLibraryWatchers 在媒体库或存储配置变更后重建监听。
func (s *Server) refreshLibraryWatchers() {
	if s.libraryWatcher != nil {
		s.libraryWatcher.RefreshAll()
	}
}

func (w *libraryWatcher) loop() {
	for {
		select {
		case event, ok := <-w.fw.Events:
			if !ok {
				return
			}
			w.handle(event)
		case err, ok := <-w.fw.Errors:
			if !ok {
				return
			}
			if err != nil {
				log.Printf("[atana] 媒体库文件监听错误: %v", err)
			}
		case <-w.done:
			return
		}
	}
}

// RefreshAll 根据当前媒体库配置重建全部监听目录。
func (w *libraryWatcher) RefreshAll() {
	w.mu.Lock()
	defer w.mu.Unlock()
	// 停止已有防抖计时器并清空监听目录。
	for _, lib := range w.libs {
		if lib.timer != nil {
			lib.timer.Stop()
		}
		for _, path := range lib.dirs {
			_ = w.fw.Remove(path)
		}
	}
	w.libs = map[uint]*watchedLibrary{}
	w.dirToLib = map[string]map[uint]bool{}

	var libraries []model.Library
	w.s.db.Find(&libraries)
	for i := range libraries {
		root, ok := w.s.localLibraryRoot(&libraries[i])
		if !ok {
			continue
		}
		lib := &watchedLibrary{id: libraries[i].ID, root: filepath.Clean(root), dirs: map[string]string{}}
		w.libs[lib.id] = lib
		watchRoot := root
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			watchRoot = nearestExistingDirectory(root)
		}
		if watchRoot != "" {
			if watchRoot == root {
				w.addDirLocked(lib, watchRoot, 0)
			} else {
				w.addWatchLocked(lib, watchRoot)
			}
		}
	}
}

// localLibraryRoot 返回本地存储媒体库对应的目标目录；非本地存储或路径无效时返回 false。
func (s *Server) localLibraryRoot(library *model.Library) (string, bool) {
	var storage model.Storage
	if err := s.db.First(&storage, library.StorageID).Error; err != nil {
		return "", false
	}
	if storage.Type != "local" {
		return "", false
	}
	adapter, err := providers.BuildStorageAdapter(storage)
	if err != nil {
		return "", false
	}
	local, ok := adapter.(providers.LocalPathProvider)
	if !ok {
		return "", false
	}
	full, ok := local.LocalPath(library.RootPath)
	if !ok {
		return "", false
	}
	return full, true
}

// nearestExistingDirectory 找到目标路径最近的现存目录，用于在媒体库根目录尚未创建时监听其创建。
func nearestExistingDirectory(path string) string {
	current := filepath.Clean(path)
	for {
		info, err := os.Stat(current)
		if err == nil && info.IsDir() {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
		current = parent
	}
}

// addWatchLocked 只监听单个目录，调用方需持有锁。
func (w *libraryWatcher) addWatchLocked(lib *watchedLibrary, dir string) {
	key := watchKey(dir)
	if _, exists := lib.dirs[key]; exists {
		return
	}
	if err := w.fw.Add(dir); err != nil {
		return
	}
	lib.dirs[key] = dir
	if w.dirToLib[key] == nil {
		w.dirToLib[key] = map[uint]bool{}
	}
	w.dirToLib[key][lib.id] = true
}

// addDirLocked 递归监听目录及其子目录，调用方需持有锁。
func (w *libraryWatcher) addDirLocked(lib *watchedLibrary, dir string, depth int) {
	if depth > watchMaxDepth {
		return
	}
	key := watchKey(dir)
	if _, exists := lib.dirs[key]; exists {
		return
	}
	w.addWatchLocked(lib, dir)
	if _, exists := lib.dirs[key]; !exists {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		w.addDirLocked(lib, filepath.Join(dir, entry.Name()), depth+1)
	}
}

// removeTreeLocked 移除某个目录及其子目录的监听记录，调用方需持有锁。
func (w *libraryWatcher) removeTreeLocked(dir string) {
	key := watchKey(dir)
	prefix := key + string(filepath.Separator)
	for _, lib := range w.libs {
		for dirKey, path := range lib.dirs {
			if dirKey == key || strings.HasPrefix(dirKey, prefix) {
				delete(lib.dirs, dirKey)
				delete(w.dirToLib, dirKey)
				_ = w.fw.Remove(path)
			}
		}
		delete(w.dirToLib, key)
	}
}

func (w *libraryWatcher) handle(event fsnotify.Event) {
	if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
		return
	}
	name := filepath.Clean(event.Name)
	parentKey := watchKey(filepath.Dir(name))

	w.mu.Lock()
	libIDs := make([]uint, 0, len(w.dirToLib[parentKey]))
	for id := range w.dirToLib[parentKey] {
		if _, exists := w.libs[id]; exists {
			libIDs = append(libIDs, id)
		}
	}
	w.mu.Unlock()
	if len(libIDs) == 0 {
		return
	}

	isDir := false
	if info, err := os.Stat(name); err == nil {
		isDir = info.IsDir()
	} else {
		w.mu.Lock()
		_, watchedDir := w.dirToLib[watchKey(name)]
		w.mu.Unlock()
		isDir = watchedDir || filepath.Ext(name) == ""
	}

	for _, id := range libIDs {
		w.mu.Lock()
		lib := w.libs[id]
		if lib == nil {
			w.mu.Unlock()
			continue
		}
		inLibrary := pathWithin(lib.root, name)
		isRootAncestor := pathWithin(name, lib.root)
		shouldTrigger := false

		if isDir && isRootAncestor && event.Op&fsnotify.Create != 0 {
			// 媒体库根目录可能还不存在；逐级接管其创建路径，直到根目录出现。
			if watchKey(name) == watchKey(lib.root) {
				w.addDirLocked(lib, lib.root, 0)
				shouldTrigger = true
			} else {
				w.addWatchLocked(lib, name)
			}
		} else if inLibrary {
			if isDir {
				if event.Op&fsnotify.Create != 0 {
					w.addDirLocked(lib, name, 0)
				} else if event.Op&fsnotify.Remove != 0 {
					w.removeTreeLocked(name)
					if watchKey(name) == watchKey(lib.root) {
						if anchor := nearestExistingDirectory(lib.root); anchor != "" {
						w.addWatchLocked(lib, anchor)
						shouldTrigger = false
					}
				}
				}
				// Rename 事件保留旧路径的监听记录，以兼容 fsnotify 的路径上报行为。
				shouldTrigger = event.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) != 0
			} else {
				shouldTrigger = isVideoFile(filepath.Base(name))
			}
		}
		w.mu.Unlock()
		if shouldTrigger {
			w.trigger(id)
		}
	}
}

// pathWithin 判断 target 是否等于或位于 base 目录内。
func pathWithin(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// trigger 重置防抖计时器，待文件变动稳定后触发扫描。
func (w *libraryWatcher) trigger(libraryID uint) {
	w.triggerAfter(libraryID, watchDebounce)
}

func (w *libraryWatcher) triggerAfter(libraryID uint, delay time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	lib := w.libs[libraryID]
	if lib == nil {
		return
	}
	if lib.timer != nil {
		lib.timer.Stop()
	}
	lib.timer = time.AfterFunc(delay, func() {
		w.runScan(libraryID)
	})
}

// runScan 提交自动扫描任务；若该媒体库正在扫描或已排队，则延后重试，避免漏掉扫描期间的变动。
func (w *libraryWatcher) runScan(libraryID uint) {
	w.mu.Lock()
	lib := w.libs[libraryID]
	if lib == nil {
		w.mu.Unlock()
		return
	}
	lib.timer = nil
	w.mu.Unlock()

	if raw, found := w.s.cache.Get(context.Background(), scanCacheKey(libraryID)); found {
		var status scanStatusPayload
		if err := json.Unmarshal(raw, &status); err == nil && (status.Status == "running" || status.Status == "queued") {
			w.triggerAfter(libraryID, watchScanRetry)
			return
		}
	}
	w.s.saveScanStatus(libraryID, scanStatusPayload{
		Status:    "queued",
		Message:   watchScanQueued,
		StartedAt: time.Now().Format(time.RFC3339),
	})
	if _, err := w.s.queue.Enqueue(context.Background(), "library:scan", map[string]uint{"library_id": libraryID}); err != nil {
		log.Printf("[atana] 提交自动扫描任务失败(媒体库 %d): %v", libraryID, err)
	}
}
