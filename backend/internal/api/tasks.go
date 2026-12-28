package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"atana/internal/model"
	"atana/internal/queue"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/sse"
)

// maxTaskRecords 限制内存中保留的任务数量，避免长时间运行后无限增长。
const maxTaskRecords = 300

type taskRecord struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at,omitempty"`
	// 单集刮削任务携带分组信息，前端按剧集聚合展示。
	GroupKey   string `json:"group_key,omitempty"`
	GroupTitle string `json:"group_title,omitempty"`
	SubTitle   string `json:"subtitle,omitempty"`
}

type taskRegistry struct {
	mu      sync.Mutex
	records map[string]*taskRecord
	order   []string
}

func newTaskRegistry() *taskRegistry {
	return &taskRegistry{records: map[string]*taskRecord{}}
}

func (r *taskRegistry) add(record *taskRecord) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.insertLocked(record)
}

// reserve 预留尚未执行的任务记录，若任务已经开始则保留原记录。
func (r *taskRegistry) reserve(record *taskRecord) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.records[record.ID]; exists {
		return
	}
	r.insertLocked(record)
}

func (r *taskRegistry) insertLocked(record *taskRecord) {
	if record.ID == "" {
		record.ID = record.StartedAt + record.Type
	}
	// 已预留的记录（如扫描后批量入队的单集刮削）只更新内容，不重复插入顺序表。
	if _, exists := r.records[record.ID]; !exists {
		r.order = append(r.order, record.ID)
	}
	r.records[record.ID] = record
	for len(r.order) > maxTaskRecords {
		oldest := r.order[0]
		r.order = r.order[1:]
		delete(r.records, oldest)
	}
}

// start 将已预留的任务记录标记为执行中，返回 nil 表示该任务未预留记录。
func (r *taskRegistry) start(id string) *taskRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.records[id]
	if !ok {
		return nil
	}
	record.Status = "running"
	record.StartedAt = time.Now().Format(time.RFC3339)
	return record
}

func (r *taskRegistry) update(id, status, message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.records[id]
	if !ok {
		return
	}
	record.Status = status
	if message != "" {
		record.Message = message
	}
	record.FinishedAt = time.Now().Format(time.RFC3339)
}

// list 返回按开始时间倒序排列的任务快照。
func (r *taskRegistry) list() []taskRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]taskRecord, 0, len(r.order))
	for i := len(r.order) - 1; i >= 0; i-- {
		if record, ok := r.records[r.order[i]]; ok {
			items = append(items, *record)
		}
	}
	return items
}

func (r *taskRegistry) clearFinished() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	removed := 0
	kept := make([]string, 0, len(r.order))
	for _, id := range r.order {
		record, ok := r.records[id]
		if !ok {
			continue
		}
		if record.Status == "done" || record.Status == "failed" {
			delete(r.records, id)
			removed++
			continue
		}
		kept = append(kept, id)
	}
	r.order = kept
	return removed
}

// beginTask 在任务开始执行时登记任务记录，尽量把资源名称写进标题便于识别。
func (s *Server) beginTask(task queue.Task) *taskRecord {
	// 扫描阶段已预留的单集刮削记录直接转为执行中，避免重复登记。
	if record := s.tasks.start(task.ID); record != nil {
		return record
	}
	record := &taskRecord{
		ID:        task.ID,
		Type:      task.Type,
		Status:    "running",
		StartedAt: time.Now().Format(time.RFC3339),
	}
	switch task.Type {
	case "library:scan":
		var payload struct {
			LibraryID uint `json:"library_id"`
		}
		if err := json.Unmarshal(task.Payload, &payload); err == nil {
			var library model.Library
			if err := s.db.First(&library, payload.LibraryID).Error; err == nil {
				record.Title = "扫描媒体库 · " + library.Name
			}
		}
	case "movie:scrape":
		var payload struct {
			MovieID uint `json:"movie_id"`
		}
		if err := json.Unmarshal(task.Payload, &payload); err == nil {
			var movie model.Movie
			if err := s.db.First(&movie, payload.MovieID).Error; err == nil {
				if movie.MediaType == "tv" {
					fillEpisodeTask(record, &movie)
				} else {
					record.Title = "刮削影片 · " + movie.Title
				}
			}
		}
	case "series:scrape":
		var payload struct {
			SeriesID uint `json:"series_id"`
		}
		if err := json.Unmarshal(task.Payload, &payload); err == nil {
			var series model.Series
			if err := s.db.First(&series, payload.SeriesID).Error; err == nil {
				record.Title = "刮削剧集 · " + series.Title
			}
		}
	}
	if record.Title == "" {
		record.Title = task.Type
	}
	s.tasks.add(record)
	return record
}

// fillEpisodeTask 写入单集刮削任务在任务列表中的展示信息，扫描预留与执行登记共用。
func fillEpisodeTask(record *taskRecord, movie *model.Movie) {
	record.Title = "刮削单集 · " + episodeLabel(movie)
	record.SubTitle = episodeTag(movie)
	// 归属剧集的单集任务按剧集聚合，前端折叠为「刮削剧集 · 剧名（完成/总数）」。
	if movie.SeriesID != 0 {
		record.GroupKey = fmt.Sprintf("series:%d", movie.SeriesID)
		record.GroupTitle = movie.Title
	}
}

// reserveEpisodeScrape 在单集刮削任务批量入队时预留任务记录，
// 让任务列表在刮削开始前即可显示该剧集的单集总数。
func (s *Server) reserveEpisodeScrape(id string, movie *model.Movie) {
	if id == "" {
		return
	}
	record := &taskRecord{
		ID:        id,
		Type:      "movie:scrape",
		Status:    "queued",
		StartedAt: time.Now().Format(time.RFC3339),
	}
	fillEpisodeTask(record, movie)
	s.tasks.reserve(record)
}

// episodeTag 返回任务列表中单集使用的季集标识，如「S01E02」。
func episodeTag(movie *model.Movie) string {
	if movie.SeasonNumber > 0 {
		return fmt.Sprintf("S%02dE%02d", movie.SeasonNumber, movie.EpisodeNumber)
	}
	return ""
}

// finishTask 更新任务最终状态，失败时记录错误信息。
func (s *Server) finishTask(record *taskRecord, err error) {
	if record == nil {
		return
	}
	if err != nil {
		s.tasks.update(record.ID, "failed", err.Error())
		return
	}
	s.tasks.update(record.ID, "done", "")
}

// taskSummary 返回任务快照及活跃、失败数量，列表接口与 SSE 推送共用。
func (s *Server) taskSummary() ([]taskRecord, int, int) {
	items := s.tasks.list()
	active := 0
	failed := 0
	for _, item := range items {
		if item.Status == "running" || item.Status == "queued" {
			active++
		}
		if item.Status == "failed" {
			failed++
		}
	}
	return items, active, failed
}

// taskSnapshot 序列化任务列表并生成内容指纹，指纹未变化时无需重复推送。
func (s *Server) taskSnapshot() ([]byte, string) {
	items, active, failed := s.taskSummary()
	payload, err := json.Marshal(utils.H{"items": items, "total": len(items), "active": active, "failed": failed})
	if err != nil {
		return nil, ""
	}
	var signature strings.Builder
	fmt.Fprintf(&signature, "%d|%d|%d", len(items), active, failed)
	for _, item := range items {
		signature.WriteString("|")
		signature.WriteString(item.ID)
		signature.WriteString(item.Status)
		signature.WriteString(item.Message)
	}
	return payload, signature.String()
}

func (s *Server) listTasks(c *app.RequestContext) {
	items, active, failed := s.taskSummary()
	ok(c, utils.H{"items": items, "total": len(items), "active": active, "failed": failed})
}

// streamTasks 通过 SSE 持续推送任务列表变更，替代前端轮询。
func (s *Server) streamTasks(ctx context.Context, c *app.RequestContext) {
	writer := sse.NewWriter(c)
	defer writer.Close()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	last := ""
	ticks := 0
	for {
		if payload, signature := s.taskSnapshot(); signature != last {
			if err := writer.WriteEvent("", "tasks", payload); err != nil {
				return
			}
			last = signature
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ticks++
			// 定期发送保活帧，避免代理或浏览器判定连接空闲。
			if ticks%15 == 0 {
				if err := writer.WriteKeepAlive(); err != nil {
					return
				}
			}
		}
	}
}

func (s *Server) clearTasks(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	removed := s.tasks.clearFinished()
	ok(c, utils.H{"removed": removed})
}
