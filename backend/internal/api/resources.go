package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"atana/internal/auth"
	"atana/internal/model"
	"atana/internal/providers"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func testResponse(c *app.RequestContext, err error) {
	if err != nil {
		ok(c, utils.H{"ok": false, "message": err.Error()})
		return
	}
	ok(c, utils.H{"ok": true, "message": "连接测试成功"})
}

// ---------- 媒体库 ----------

type libraryDTO struct {
	model.Library
	StorageName string `json:"storage_name"`
	StorageType string `json:"storage_type"`
	MovieCount  int64  `json:"movie_count"`
	SeriesCount int64  `json:"series_count"`
}

func (s *Server) listLibraries(c *app.RequestContext) {
	user := currentUser(c)
	query := s.db.Model(&model.Library{}).Order("id ASC")
	if !isAdmin(user) {
		ids := s.userLibraryIDs(user.ID)
		if len(ids) == 0 {
			ok(c, utils.H{"items": []libraryDTO{}, "total": 0})
			return
		}
		query = query.Where("id IN ?", ids)
	}
	var libraries []model.Library
	query.Find(&libraries)
	items := make([]libraryDTO, 0, len(libraries))
	for _, library := range libraries {
		item := libraryDTO{Library: library}
		var storage model.Storage
		if err := s.db.Select("name", "type").First(&storage, library.StorageID).Error; err == nil {
			item.StorageName = storage.Name
			item.StorageType = storage.Type
		}
		s.db.Model(&model.Movie{}).Where("library_id = ?", library.ID).Count(&item.MovieCount)
		if strings.EqualFold(strings.TrimSpace(library.MediaType), "tv") {
			s.db.Model(&model.Series{}).Where("library_id = ?", library.ID).Count(&item.SeriesCount)
		}
		items = append(items, item)
	}
	ok(c, utils.H{"items": items, "total": len(items)})
}

type libraryInput struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	StorageID      uint   `json:"storage_id"`
	RootPath       string `json:"root_path"`
	ScrapeSourceID uint   `json:"scrape_source_id"`
	MediaType      string `json:"media_type"`
}

// normalizeMediaType 归一化媒体库类型，仅 tv 表示电视剧库，其余按影片库处理。
func normalizeMediaType(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "tv") {
		return "tv"
	}
	return "movie"
}

func (s *Server) createLibrary(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var input libraryInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		fail(c, consts.StatusBadRequest, "媒体库名称不能为空")
		return
	}
	if input.StorageID == 0 {
		fail(c, consts.StatusBadRequest, "请选择存储位置")
		return
	}
	var storage model.Storage
	if err := s.db.First(&storage, input.StorageID).Error; err != nil {
		fail(c, consts.StatusBadRequest, "所选存储不存在")
		return
	}
	library := model.Library{
		Name: strings.TrimSpace(input.Name), Description: strings.TrimSpace(input.Description),
		StorageID: input.StorageID, RootPath: strings.Trim(strings.TrimSpace(input.RootPath), "/"),
		ScrapeSourceID: input.ScrapeSourceID,
		MediaType:      normalizeMediaType(input.MediaType),
	}
	if err := s.db.Create(&library).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建媒体库失败: "+err.Error())
		return
	}
	s.refreshLibraryWatchers()
	ok(c, libraryDTO{Library: library, StorageName: storage.Name, StorageType: storage.Type})
}

func (s *Server) updateLibrary(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var library model.Library
	if err := s.db.First(&library, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "媒体库不存在")
		return
	}
	var input libraryInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		fail(c, consts.StatusBadRequest, "媒体库名称不能为空")
		return
	}
	if input.StorageID != 0 {
		var storage model.Storage
		if err := s.db.First(&storage, input.StorageID).Error; err != nil {
			fail(c, consts.StatusBadRequest, "所选存储不存在")
			return
		}
		library.StorageID = input.StorageID
	}
	library.Name = strings.TrimSpace(input.Name)
	library.Description = strings.TrimSpace(input.Description)
	library.RootPath = strings.Trim(strings.TrimSpace(input.RootPath), "/")
	library.ScrapeSourceID = input.ScrapeSourceID
	library.MediaType = normalizeMediaType(input.MediaType)
	if err := s.db.Save(&library).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存媒体库失败: "+err.Error())
		return
	}
	s.refreshLibraryWatchers()
	ok(c, libraryDTO{Library: library})
}

func (s *Server) deleteLibrary(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var library model.Library
	if err := s.db.First(&library, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "媒体库不存在")
		return
	}
	var movies []model.Movie
	s.db.Where("library_id = ?", id).Find(&movies)
	for _, movie := range movies {
		s.db.Where("movie_id = ?", movie.ID).Delete(&model.MovieActor{})
		s.db.Where("movie_id = ?", movie.ID).Delete(&model.MovieCategory{})
		s.db.Where("movie_id = ?", movie.ID).Delete(&model.Subtitle{})
	}
	s.db.Where("library_id = ?", id).Delete(&model.Movie{})
	var seriesList []model.Series
	s.db.Where("library_id = ?", id).Find(&seriesList)
	for _, series := range seriesList {
		s.db.Where("series_id = ?", series.ID).Delete(&model.Season{})
		s.db.Where("series_id = ?", series.ID).Delete(&model.SeriesActor{})
		s.db.Where("series_id = ?", series.ID).Delete(&model.SeriesCategory{})
	}
	s.db.Where("library_id = ?", id).Delete(&model.Series{})
	s.db.Where("library_id = ?", id).Delete(&model.RemovedFile{})
	s.db.Where("library_id = ?", id).Delete(&model.LibraryPermission{})
	s.db.Delete(&library)
	s.refreshLibraryWatchers()
	ok(c, utils.H{"deleted": true})
}

type scanStatusPayload struct {
	Status     string `json:"status"`
	Message    string `json:"message"`
	Imported   int    `json:"imported"`
	Updated    int    `json:"updated"`
	Skipped    int    `json:"skipped"`
	Removed    int    `json:"removed"`
	Total      int    `json:"total"`
	StartedAt  string `json:"started_at,omitempty"`
	FinishedAt string `json:"finished_at,omitempty"`
}

func scanCacheKey(libraryID uint) string {
	return fmt.Sprintf("atana:scan:%d", libraryID)
}

func (s *Server) saveScanStatus(libraryID uint, payload scanStatusPayload) {
	raw, _ := json.Marshal(payload)
	_ = s.cache.Set(context.Background(), scanCacheKey(libraryID), raw, 24*time.Hour)
}

func (s *Server) scanLibrary(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var library model.Library
	if err := s.db.First(&library, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "媒体库不存在")
		return
	}
	status := scanStatusPayload{
		Status:    "queued",
		Message:   "扫描任务已提交，等待执行",
		StartedAt: time.Now().Format(time.RFC3339),
	}
	s.saveScanStatus(id, status)
	taskID, err := s.queue.Enqueue(context.Background(), "library:scan", map[string]uint{"library_id": id})
	if err != nil {
		status.Status = "failed"
		status.Message = "提交扫描任务失败: " + err.Error()
		s.saveScanStatus(id, status)
		fail(c, consts.StatusInternalServerError, status.Message)
		return
	}
	ok(c, utils.H{"task_id": taskID, "status": "queued"})
}

func (s *Server) scanStatus(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	raw, found := s.cache.Get(context.Background(), scanCacheKey(id))
	if !found {
		ok(c, scanStatusPayload{Status: "idle", Message: "尚未执行扫描"})
		return
	}
	var status scanStatusPayload
	if err := json.Unmarshal(raw, &status); err != nil {
		ok(c, scanStatusPayload{Status: "idle", Message: "尚未执行扫描"})
		return
	}
	ok(c, status)
}

func (s *Server) loadAdapterForLibrary(library *model.Library) (providers.StorageAdapter, error) {
	var storage model.Storage
	if err := s.db.First(&storage, library.StorageID).Error; err != nil {
		return nil, fmt.Errorf("媒体库绑定的存储不存在")
	}
	return providers.BuildStorageAdapter(storage)
}

func (s *Server) libraryFiles(c *app.RequestContext) {
	user := currentUser(c)
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var library model.Library
	if err := s.db.First(&library, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "媒体库不存在")
		return
	}
	if !s.canAccessLibrary(user, id) {
		fail(c, consts.StatusForbidden, "无权访问该媒体库")
		return
	}
	adapter, err := s.loadAdapterForLibrary(&library)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	dir := c.Query("path")
	if dir == "" {
		dir = library.RootPath
	} else if library.RootPath != "" && !strings.HasPrefix(dir, library.RootPath) {
		dir = strings.Trim(library.RootPath, "/") + "/" + strings.TrimLeft(dir, "/")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	entries, err := adapter.List(ctx, dir)
	if err != nil {
		fail(c, consts.StatusBadGateway, "读取目录失败: "+err.Error())
		return
	}
	if entries == nil {
		entries = []providers.StorageEntry{}
	}
	ok(c, utils.H{"items": entries, "path": dir})
}

// ---------- 存储位置 ----------

func (s *Server) listStorages(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var storages []model.Storage
	s.db.Order("id ASC").Find(&storages)
	if storages == nil {
		storages = []model.Storage{}
	}
	ok(c, utils.H{"items": storages, "total": len(storages), "schemas": providers.StorageConfigSchema()})
}

type storageInput struct {
	Name    string            `json:"name"`
	Type    string            `json:"type"`
	Config  map[string]string `json:"config"`
	Enabled *bool             `json:"enabled"`
}

func (s *Server) createStorage(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var input storageInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Type) == "" {
		fail(c, consts.StatusBadRequest, "名称与存储类型不能为空")
		return
	}
	if _, okType := providers.StorageConfigSchema()[input.Type]; !okType {
		fail(c, consts.StatusBadRequest, "不支持的存储类型")
		return
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	if input.Config == nil {
		input.Config = map[string]string{}
	}
	storage := model.Storage{Name: strings.TrimSpace(input.Name), Type: input.Type, Config: input.Config, Enabled: enabled}
	if err := s.db.Create(&storage).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建存储失败: "+err.Error())
		return
	}
	ok(c, storage)
}

func (s *Server) updateStorage(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var storage model.Storage
	if err := s.db.First(&storage, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "存储不存在")
		return
	}
	var input storageInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) != "" {
		storage.Name = strings.TrimSpace(input.Name)
	}
	if strings.TrimSpace(input.Type) != "" {
		if _, okType := providers.StorageConfigSchema()[input.Type]; !okType {
			fail(c, consts.StatusBadRequest, "不支持的存储类型")
			return
		}
		storage.Type = input.Type
	}
	if input.Config != nil {
		storage.Config = input.Config
	}
	if input.Enabled != nil {
		storage.Enabled = *input.Enabled
	}
	if err := s.db.Save(&storage).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存存储失败: "+err.Error())
		return
	}
	s.refreshLibraryWatchers()
	ok(c, storage)
}

func (s *Server) deleteStorage(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var libraryCount int64
	s.db.Model(&model.Library{}).Where("storage_id = ?", id).Count(&libraryCount)
	if libraryCount > 0 {
		fail(c, consts.StatusConflict, "该存储仍被媒体库使用，请先调整媒体库绑定")
		return
	}
	var storage model.Storage
	if err := s.db.First(&storage, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "存储不存在")
		return
	}
	s.db.Delete(&storage)
	ok(c, utils.H{"deleted": true})
}

func (s *Server) testStorage(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var storage model.Storage
	if err := s.db.First(&storage, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "存储不存在")
		return
	}
	adapter, err := providers.BuildStorageAdapter(storage)
	if err != nil {
		testResponse(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	testResponse(c, adapter.Test(ctx))
}

func (s *Server) storageFiles(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var storage model.Storage
	if err := s.db.First(&storage, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "存储不存在")
		return
	}
	adapter, err := providers.BuildStorageAdapter(storage)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	entries, err := adapter.List(ctx, c.Query("path"))
	if err != nil {
		fail(c, consts.StatusBadGateway, "读取目录失败: "+err.Error())
		return
	}
	if entries == nil {
		entries = []providers.StorageEntry{}
	}
	ok(c, utils.H{"items": entries})
}

// ---------- 刮削源 ----------

func (s *Server) listScrapeSources(c *app.RequestContext) {
	var sources []model.ScrapeSource
	s.db.Order("priority ASC, id ASC").Find(&sources)
	if sources == nil {
		sources = []model.ScrapeSource{}
	}
	ok(c, utils.H{"items": sources, "total": len(sources)})
}

type scrapeSourceInput struct {
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	BaseURL  string            `json:"base_url"`
	APIKey   string            `json:"api_key"`
	Config   map[string]string `json:"config"`
	Enabled  *bool             `json:"enabled"`
	Priority int               `json:"priority"`
}

func (s *Server) createScrapeSource(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var input scrapeSourceInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		fail(c, consts.StatusBadRequest, "名称不能为空")
		return
	}
	switch input.Type {
	case "tmdb", "tvdb", "stash":
	default:
		fail(c, consts.StatusBadRequest, "不支持的刮削源类型")
		return
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	if input.Config == nil {
		input.Config = map[string]string{}
	}
	source := model.ScrapeSource{
		Name: strings.TrimSpace(input.Name), Type: input.Type, BaseURL: strings.TrimSpace(input.BaseURL),
		APIKey: strings.TrimSpace(input.APIKey), Config: input.Config, Enabled: enabled, Priority: input.Priority,
	}
	if err := s.db.Create(&source).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建刮削源失败: "+err.Error())
		return
	}
	ok(c, source)
}

func (s *Server) updateScrapeSource(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var source model.ScrapeSource
	if err := s.db.First(&source, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "刮削源不存在")
		return
	}
	var input scrapeSourceInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) != "" {
		source.Name = strings.TrimSpace(input.Name)
	}
	if input.Type != "" {
		source.Type = input.Type
	}
	source.BaseURL = strings.TrimSpace(input.BaseURL)
	source.APIKey = strings.TrimSpace(input.APIKey)
	if input.Config != nil {
		source.Config = input.Config
	}
	if input.Enabled != nil {
		source.Enabled = *input.Enabled
	}
	source.Priority = input.Priority
	if err := s.db.Save(&source).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存刮削源失败: "+err.Error())
		return
	}
	ok(c, source)
}

func (s *Server) deleteScrapeSource(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var source model.ScrapeSource
	if err := s.db.First(&source, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "刮削源不存在")
		return
	}
	s.db.Where("scrape_source_id = ?", id).Model(&model.Library{}).Update("scrape_source_id", 0)
	s.db.Delete(&source)
	ok(c, utils.H{"deleted": true})
}

func (s *Server) testScrapeSource(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var source model.ScrapeSource
	if err := s.db.First(&source, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "刮削源不存在")
		return
	}
	scraper, err := providers.BuildScraper(source)
	if err != nil {
		testResponse(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	testResponse(c, scraper.Test(ctx))
}

// ---------- 字幕源 ----------

func (s *Server) listSubtitleSources(c *app.RequestContext) {
	var sources []model.SubtitleSource
	s.db.Order("id ASC").Find(&sources)
	if sources == nil {
		sources = []model.SubtitleSource{}
	}
	ok(c, utils.H{"items": sources, "total": len(sources)})
}

type subtitleSourceInput struct {
	Name    string            `json:"name"`
	Type    string            `json:"type"`
	Config  map[string]string `json:"config"`
	Enabled *bool             `json:"enabled"`
}

func (s *Server) createSubtitleSource(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var input subtitleSourceInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		fail(c, consts.StatusBadRequest, "名称不能为空")
		return
	}
	switch input.Type {
	case "thunder", "subtitlecat", "custom":
	default:
		fail(c, consts.StatusBadRequest, "不支持的字幕源类型")
		return
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	if input.Config == nil {
		input.Config = map[string]string{}
	}
	source := model.SubtitleSource{Name: strings.TrimSpace(input.Name), Type: input.Type, Config: input.Config, Enabled: enabled}
	if err := s.db.Create(&source).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建字幕源失败: "+err.Error())
		return
	}
	ok(c, source)
}

func (s *Server) updateSubtitleSource(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var source model.SubtitleSource
	if err := s.db.First(&source, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "字幕源不存在")
		return
	}
	var input subtitleSourceInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) != "" {
		source.Name = strings.TrimSpace(input.Name)
	}
	if input.Type != "" {
		source.Type = input.Type
	}
	if input.Config != nil {
		source.Config = input.Config
	}
	if input.Enabled != nil {
		source.Enabled = *input.Enabled
	}
	if err := s.db.Save(&source).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存字幕源失败: "+err.Error())
		return
	}
	ok(c, source)
}

func (s *Server) deleteSubtitleSource(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var source model.SubtitleSource
	if err := s.db.First(&source, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "字幕源不存在")
		return
	}
	s.db.Delete(&source)
	ok(c, utils.H{"deleted": true})
}

func (s *Server) testSubtitleSource(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var source model.SubtitleSource
	if err := s.db.First(&source, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "字幕源不存在")
		return
	}
	provider, err := providers.BuildSubtitleProvider(source)
	if err != nil {
		testResponse(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	testResponse(c, provider.Test(ctx))
}

// ---------- 翻译服务 ----------

func (s *Server) listTranslateProviders(c *app.RequestContext) {
	var items []model.TranslateProvider
	s.db.Order("id ASC").Find(&items)
	if items == nil {
		items = []model.TranslateProvider{}
	}
	ok(c, utils.H{"items": items, "total": len(items)})
}

type translateProviderInput struct {
	Name    string            `json:"name"`
	Type    string            `json:"type"`
	Config  map[string]string `json:"config"`
	Enabled *bool             `json:"enabled"`
}

func (s *Server) createTranslateProvider(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var input translateProviderInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		fail(c, consts.StatusBadRequest, "名称不能为空")
		return
	}
	switch input.Type {
	case "google", "microsoft", "baidu", "youdao", "ai":
	default:
		fail(c, consts.StatusBadRequest, "不支持的翻译服务类型")
		return
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	if input.Config == nil {
		input.Config = map[string]string{}
	}
	provider := model.TranslateProvider{Name: strings.TrimSpace(input.Name), Type: input.Type, Config: input.Config, Enabled: enabled}
	if err := s.db.Create(&provider).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建翻译服务失败: "+err.Error())
		return
	}
	ok(c, provider)
}

func (s *Server) updateTranslateProvider(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var provider model.TranslateProvider
	if err := s.db.First(&provider, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "翻译服务不存在")
		return
	}
	var input translateProviderInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) != "" {
		provider.Name = strings.TrimSpace(input.Name)
	}
	if input.Type != "" {
		provider.Type = input.Type
	}
	if input.Config != nil {
		provider.Config = input.Config
	}
	if input.Enabled != nil {
		provider.Enabled = *input.Enabled
	}
	if err := s.db.Save(&provider).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存翻译服务失败: "+err.Error())
		return
	}
	ok(c, provider)
}

func (s *Server) deleteTranslateProvider(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var provider model.TranslateProvider
	if err := s.db.First(&provider, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "翻译服务不存在")
		return
	}
	s.db.Delete(&provider)
	ok(c, utils.H{"deleted": true})
}

func (s *Server) testTranslateProvider(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var provider model.TranslateProvider
	if err := s.db.First(&provider, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "翻译服务不存在")
		return
	}
	translator, err := providers.BuildTranslator(provider)
	if err != nil {
		testResponse(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	testResponse(c, translator.Test(ctx))
}

// ---------- 用户与媒体库权限 ----------

func (s *Server) listUsers(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var users []model.User
	s.db.Order("id ASC").Find(&users)
	items := make([]userDTO, 0, len(users))
	for _, user := range users {
		items = append(items, s.toUserDTO(user))
	}
	ok(c, utils.H{"items": items, "total": len(items)})
}

type userInput struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	LibraryIDs  []uint `json:"library_ids"`
}

func (s *Server) createUser(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var input userInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	if len(input.Username) < 3 {
		fail(c, consts.StatusBadRequest, "用户名至少 3 个字符")
		return
	}
	if len(input.Password) < 6 {
		fail(c, consts.StatusBadRequest, "密码至少 6 个字符")
		return
	}
	var exists int64
	s.db.Model(&model.User{}).Where("username = ?", input.Username).Count(&exists)
	if exists > 0 {
		fail(c, consts.StatusConflict, "用户名已被占用")
		return
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		fail(c, consts.StatusInternalServerError, "密码加密失败")
		return
	}
	role := input.Role
	if role != "admin" {
		role = "user"
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = input.Username
	}
	user := model.User{Username: input.Username, PasswordHash: hash, DisplayName: displayName, Role: role}
	if err := s.db.Create(&user).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建用户失败: "+err.Error())
		return
	}
	s.replaceUserLibraries(user.ID, input.LibraryIDs)
	ok(c, s.toUserDTO(user))
}

func (s *Server) replaceUserLibraries(userID uint, libraryIDs []uint) {
	s.db.Where("user_id = ?", userID).Delete(&model.LibraryPermission{})
	seen := map[uint]bool{}
	for _, libraryID := range libraryIDs {
		if libraryID == 0 || seen[libraryID] {
			continue
		}
		seen[libraryID] = true
		var count int64
		s.db.Model(&model.Library{}).Where("id = ?", libraryID).Count(&count)
		if count == 0 {
			continue
		}
		_ = s.db.Create(&model.LibraryPermission{UserID: userID, LibraryID: libraryID}).Error
	}
}

func (s *Server) updateUser(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "用户不存在")
		return
	}
	var input userInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.DisplayName) != "" {
		user.DisplayName = strings.TrimSpace(input.DisplayName)
	}
	if input.Role == "admin" || input.Role == "user" {
		if user.Role == "admin" && input.Role != "admin" {
			var adminCount int64
			s.db.Model(&model.User{}).Where("role = ?", "admin").Count(&adminCount)
			if adminCount <= 1 {
				fail(c, consts.StatusBadRequest, "至少需要保留一个管理员账号")
				return
			}
		}
		user.Role = input.Role
	}
	if strings.TrimSpace(input.Password) != "" {
		if len(input.Password) < 6 {
			fail(c, consts.StatusBadRequest, "密码至少 6 个字符")
			return
		}
		hash, err := auth.HashPassword(input.Password)
		if err != nil {
			fail(c, consts.StatusInternalServerError, "密码加密失败")
			return
		}
		user.PasswordHash = hash
	}
	if err := s.db.Save(&user).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存用户失败: "+err.Error())
		return
	}
	if input.LibraryIDs != nil {
		s.replaceUserLibraries(user.ID, input.LibraryIDs)
	}
	ok(c, s.toUserDTO(user))
}

func (s *Server) deleteUser(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if me := currentUser(c); me != nil && me.ID == id {
		fail(c, consts.StatusBadRequest, "不能删除当前登录的账号")
		return
	}
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "用户不存在")
		return
	}
	if user.Role == "admin" {
		var adminCount int64
		s.db.Model(&model.User{}).Where("role = ?", "admin").Count(&adminCount)
		if adminCount <= 1 {
			fail(c, consts.StatusBadRequest, "至少需要保留一个管理员账号")
			return
		}
	}
	s.db.Where("user_id = ?", id).Delete(&model.LibraryPermission{})
	s.db.Delete(&user)
	ok(c, utils.H{"deleted": true})
}
