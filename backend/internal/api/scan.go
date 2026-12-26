package api

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"atana/internal/model"
	"atana/internal/providers"
	"atana/internal/queue"
)

var (
	videoExtensions = map[string]bool{
		".mp4": true, ".mkv": true, ".avi": true, ".mov": true, ".ts": true, ".m2ts": true,
		".wmv": true, ".flv": true, ".rmvb": true, ".webm": true, ".m4v": true, ".mpg": true,
	}
	codePattern = regexp.MustCompile(`(?i)([a-z]{2,10})[-_ ]?(\d{2,5})`)
	bracketPattern = regexp.MustCompile(`[\[\(【（][^\]\)】）]*[\]\)】）]`)
)

// StartWorkers 注册并启动异步任务消费者（媒体库扫描等）。
func (s *Server) StartWorkers() error {
	return s.queue.Start(func(ctx context.Context, task queue.Task) error {
		switch task.Type {
		case "library:scan":
			var payload struct {
				LibraryID uint `json:"library_id"`
			}
			if err := json.Unmarshal(task.Payload, &payload); err != nil {
				return err
			}
			return s.runLibraryScan(ctx, payload.LibraryID)
		}
		return nil
	})
}

func isVideoFile(name string) bool {
	return videoExtensions[strings.ToLower(filepath.Ext(name))]
}

func parseVideoFilename(name string) (code, title string) {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if match := codePattern.FindStringSubmatch(base); len(match) == 3 {
		code = strings.ToUpper(match[1] + "-" + match[2])
	}
	cleaned := bracketPattern.ReplaceAllString(base, " ")
	if code != "" {
		cleaned = codePattern.ReplaceAllString(cleaned, " ")
	}
	cleaned = strings.NewReplacer("_", " ", ".", " ", "-", " ").Replace(cleaned)
	title = strings.Join(strings.Fields(cleaned), " ")
	if title == "" {
		title = base
	}
	if code == "" {
		code = strings.ToUpper(strings.ReplaceAll(title, " ", "-"))
		if len(code) > 32 {
			code = code[:32]
		}
	}
	return code, title
}

func (s *Server) runLibraryScan(ctx context.Context, libraryID uint) error {
	status := scanStatusPayload{
		Status:    "running",
		Message:   "正在扫描媒体库文件...",
		StartedAt: time.Now().Format(time.RFC3339),
	}
	finishFailed := func(err error) error {
		status.Status = "failed"
		status.Message = err.Error()
		status.FinishedAt = time.Now().Format(time.RFC3339)
		s.saveScanStatus(libraryID, status)
		return err
	}
	var library model.Library
	if err := s.db.First(&library, libraryID).Error; err != nil {
		return finishFailed(fmt.Errorf("媒体库不存在: %w", err))
	}
	adapter, err := s.loadAdapterForLibrary(&library)
	if err != nil {
		return finishFailed(err)
	}
	s.saveScanStatus(libraryID, status)

	var files []providers.StorageEntry
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, err := adapter.List(ctx, dir)
		if err != nil {
			if depth == 0 {
				return err
			}
			return nil
		}
		for _, entry := range entries {
			if entry.IsDir {
				if depth < 6 {
					if err := walk(entry.Path, depth+1); err != nil {
						return err
					}
				}
				continue
			}
			if isVideoFile(entry.Name) {
				files = append(files, entry)
			}
		}
		return nil
	}
	if err := walk(library.RootPath, 0); err != nil {
		return finishFailed(fmt.Errorf("扫描目录失败: %w", err))
	}
	status.Total = len(files)
	for _, file := range files {
		var existing model.Movie
		err := s.db.Where("library_id = ? AND file_path = ?", libraryID, file.Path).First(&existing).Error
		if err == nil {
			if existing.FileSize != file.Size {
				existing.FileSize = file.Size
				s.db.Save(&existing)
				status.Updated++
			} else {
				status.Skipped++
			}
			continue
		}
		code, title := parseVideoFilename(file.Name)
		movie := model.Movie{
			LibraryID: libraryID,
			Title:     title,
			Code:      code,
			FilePath:  file.Path,
			FileSize:  file.Size,
		}
		if err := s.db.Create(&movie).Error; err == nil {
			status.Imported++
		}
	}
	status.Status = "done"
	status.Message = fmt.Sprintf("扫描完成：发现 %d 个视频，新增 %d，更新 %d，跳过 %d", status.Total, status.Imported, status.Updated, status.Skipped)
	status.FinishedAt = time.Now().Format(time.RFC3339)
	s.saveScanStatus(libraryID, status)
	return nil
}
