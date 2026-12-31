package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"atana/internal/auth"
	"atana/internal/cache"
	"atana/internal/config"
	"atana/internal/model"
	"atana/internal/queue"
	"atana/internal/store"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

type Server struct {
	cfg            *config.Config
	db             *store.DB
	cache          cache.Cache
	queue          queue.Queue
	setupMu        sync.Mutex
	collectionMu   sync.Mutex
	seriesMu       sync.Mutex
	libraryWatcher *libraryWatcher
	tasks          *taskRegistry
}

func New(cfg *config.Config, db *store.DB, c cache.Cache, q queue.Queue) *Server {
	return &Server{cfg: cfg, db: db, cache: c, queue: q, tasks: newTaskRegistry()}
}

func adapt(handler func(*app.RequestContext)) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		handler(c)
	}
}

func (s *Server) Register(h *server.Hertz) {
	s.cleanupLegacyMovieCodes()
	// 历史影片画质信息在后台按视频元数据补齐，避免阻塞服务启动。
	go s.backfillMediaSpecs()
	h.Use(s.corsMiddleware())
	h.Use(s.authMiddleware())

	api := h.Group("/api")
	get := func(path string, handler func(*app.RequestContext)) { api.GET(path, adapt(handler)) }
	post := func(path string, handler func(*app.RequestContext)) { api.POST(path, adapt(handler)) }
	put := func(path string, handler func(*app.RequestContext)) { api.PUT(path, adapt(handler)) }
	del := func(path string, handler func(*app.RequestContext)) { api.DELETE(path, adapt(handler)) }
	get("/health", s.health)
	get("/meta/types", s.metaTypes)

	post("/auth/login", s.login)
	post("/auth/register", s.register)
	get("/auth/setup-status", s.setupStatus)
	post("/auth/setup", s.setup)
	get("/auth/me", s.me)
	post("/auth/change-password", s.changePassword)

	get("/stats", s.stats)
	get("/stats/summary", s.statsSummary)
	get("/favorites", s.listFavorites)
	get("/tasks", s.listTasks)
	// SSE 实时推送任务进度，需要保留请求上下文以感知连接断开。
	api.GET("/tasks/stream", s.streamTasks)
	post("/tasks/clear", s.clearTasks)

	get("/movies", s.listMovies)
	get("/movies/facets", s.movieFacets)
	get("/movies/:id", s.getMovie)
	put("/movies/:id", s.updateMovie)
	del("/movies/:id", s.deleteMovie)
	post("/movies/:id/watched", s.setMovieWatched)
	post("/movies/:id/favorite", s.setMovieFavorite)
	get("/movies/:id/progress", s.getMovieProgress)
	post("/movies/:id/progress", s.saveMovieProgress)
	post("/movies/:id/scrape/search", s.searchMovieScrape)
	post("/movies/:id/scrape", s.scrapeMovie)
	post("/movies/:id/translate", s.translateMovie)
	get("/movies/:id/stream", s.streamMovie)
	get("/movies/:id/subtitles", s.listSubtitles)
	get("/movies/:id/embedded-subtitles", s.listEmbeddedSubtitles)
	get("/movies/:id/audio-tracks", s.listAudioTracks)
	get("/movies/:id/playback-info", s.getPlaybackInfo)
	get("/movies/:id/strm-target", s.getStrmTarget)
	get("/movies/:id/embedded-subtitles/:index", s.embeddedSubtitleFile)
	post("/movies/:id/subtitles/search", s.searchSubtitles)
	post("/movies/:id/subtitles/download", s.downloadSubtitle)
	del("/subtitles/:id", s.deleteSubtitle)
	get("/subtitles/:id/file", s.subtitleFile)

	post("/collections/sync", s.syncCollections)
	get("/collections", s.listCollections)
	get("/collections/:id", s.getCollection)

	get("/series", s.listSeries)
	get("/series/:id", s.getSeries)
	put("/series/:id", s.updateSeries)
	post("/series/:id/scrape", s.scrapeSeries)
	post("/series/:id/watched", s.setSeriesWatched)
	post("/series/:id/favorite", s.setSeriesFavorite)
	del("/series/:id", s.deleteSeries)

	get("/actors", s.listActors)
	get("/actors/:id", s.getActor)
	post("/actors", s.createActor)
	post("/actors/:id/favorite", s.setActorFavorite)
	put("/actors/:id", s.updateActor)
	del("/actors/:id", s.deleteActor)

	get("/categories", s.listCategories)
	post("/categories", s.createCategory)
	post("/categories/translate", s.translateCategories)
	put("/categories/:id", s.updateCategory)
	del("/categories/:id", s.deleteCategory)

	get("/libraries", s.listLibraries)
	post("/libraries", s.createLibrary)
	put("/libraries/:id", s.updateLibrary)
	del("/libraries/:id", s.deleteLibrary)
	post("/libraries/:id/scan", s.scanLibrary)
	get("/libraries/:id/scan/status", s.scanStatus)
	get("/libraries/:id/files", s.libraryFiles)

	get("/storages", s.listStorages)
	post("/storages", s.createStorage)
	put("/storages/:id", s.updateStorage)
	del("/storages/:id", s.deleteStorage)
	post("/storages/:id/test", s.testStorage)
	get("/storages/:id/files", s.storageFiles)

	get("/scrape-sources", s.listScrapeSources)
	post("/scrape-sources", s.createScrapeSource)
	put("/scrape-sources/:id", s.updateScrapeSource)
	del("/scrape-sources/:id", s.deleteScrapeSource)
	post("/scrape-sources/:id/test", s.testScrapeSource)

	get("/subtitle-sources", s.listSubtitleSources)
	post("/subtitle-sources", s.createSubtitleSource)
	put("/subtitle-sources/:id", s.updateSubtitleSource)
	del("/subtitle-sources/:id", s.deleteSubtitleSource)
	post("/subtitle-sources/:id/test", s.testSubtitleSource)

	get("/translate-providers", s.listTranslateProviders)
	post("/translate-providers", s.createTranslateProvider)
	put("/translate-providers/:id", s.updateTranslateProvider)
	del("/translate-providers/:id", s.deleteTranslateProvider)
	post("/translate-providers/:id/test", s.testTranslateProvider)
	post("/translate", s.translateText)

	get("/users", s.listUsers)
	post("/users", s.createUser)
	put("/users/:id", s.updateUser)
	del("/users/:id", s.deleteUser)
}

// ---------- 中间件 ----------

func (s *Server) corsMiddleware() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Range")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Expose-Headers", "Content-Range, Content-Length, Accept-Ranges")
		if string(c.Method()) == "OPTIONS" {
			c.Status(consts.StatusNoContent)
			c.Abort()
			return
		}
		c.Next(ctx)
	}
}

func (s *Server) authMiddleware() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		path := string(c.Path())
		if !strings.HasPrefix(path, "/api") {
			c.Next(ctx)
			return
		}
		switch path {
		case "/api/health",
			"/api/auth/login",
			"/api/auth/register",
			"/api/auth/setup-status",
			"/api/auth/setup":
			c.Next(ctx)
			return
		}
		token := extractToken(c)
		claims, err := auth.ParseToken(s.cfg.JWTSecret, token)
		if err != nil {
			fail(c, consts.StatusUnauthorized, err.Error())
			c.Abort()
			return
		}
		var user model.User
		if err := s.db.First(&user, claims.UserID).Error; err != nil {
			fail(c, consts.StatusUnauthorized, "用户不存在或已被删除")
			c.Abort()
			return
		}
		c.Set("user", &user)
		c.Next(ctx)
	}
}

func extractToken(c *app.RequestContext) string {
	header := string(c.GetHeader("Authorization"))
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return strings.TrimSpace(header[7:])
	}
	if token := c.Query("token"); token != "" {
		return token
	}
	return ""
}

// ---------- 通用辅助 ----------

func ok(c *app.RequestContext, data any) {
	c.JSON(consts.StatusOK, data)
}

func fail(c *app.RequestContext, status int, message string) {
	c.JSON(status, map[string]string{"error": message})
}

func bindJSON(c *app.RequestContext, target any) error {
	body, err := c.Body()
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return errors.New("请求体不能为空")
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("请求参数格式错误: %v", err)
	}
	return nil
}

func paramID(c *app.RequestContext) (uint, error) {
	value := c.Param("id")
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil || parsed == 0 {
		return 0, errors.New("无效的资源 ID")
	}
	return uint(parsed), nil
}

func queryUint(c *app.RequestContext, key string) uint {
	value := c.Query(key)
	if value == "" {
		return 0
	}
	parsed, _ := strconv.ParseUint(value, 10, 64)
	return uint(parsed)
}

func queryInt(c *app.RequestContext, key string, fallback int) int {
	value := c.Query(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func currentUser(c *app.RequestContext) *model.User {
	value, exists := c.Get("user")
	if !exists {
		return nil
	}
	user, _ := value.(*model.User)
	return user
}

func isAdmin(user *model.User) bool {
	return user != nil && user.Role == "admin"
}

// requireAdmin 在非管理员访问写接口时返回 false 并写入 403 响应。
func requireAdmin(c *app.RequestContext) (*model.User, bool) {
	user := currentUser(c)
	if !isAdmin(user) {
		fail(c, consts.StatusForbidden, "仅管理员可以执行该操作")
		return nil, false
	}
	return user, true
}

func (s *Server) userLibraryIDs(userID uint) []uint {
	var ids []uint
	_ = s.db.Model(&model.LibraryPermission{}).Where("user_id = ?", userID).Pluck("library_id", &ids).Error
	return ids
}

// accessibleLibraryIDs 返回用户可访问的媒体库；admin 返回 all=true。
func (s *Server) accessibleLibraryIDs(user *model.User) (ids []uint, all bool) {
	if isAdmin(user) {
		return nil, true
	}
	return s.userLibraryIDs(user.ID), false
}

func (s *Server) canAccessLibrary(user *model.User, libraryID uint) bool {
	if isAdmin(user) {
		return true
	}
	ids := s.userLibraryIDs(user.ID)
	for _, id := range ids {
		if id == libraryID {
			return true
		}
	}
	return false
}

// ---------- 健康检查与元数据 ----------

func (s *Server) health(c *app.RequestContext) {
	ok(c, utils.H{
		"status": "ok",
		"db":     s.db.Dialect,
		"cache":  s.cache.Name(),
		"queue":  s.queue.Name(),
	})
}

func (s *Server) metaTypes(c *app.RequestContext) {
	ok(c, utils.H{
		"storage_types": []utils.H{
			{"type": "local", "label": "本地存储"},
			{"type": "smb", "label": "SMB / NAS"},
			{"type": "openlist", "label": "OpenList"},
			{"type": "alist", "label": "Alist"},
			{"type": "aliyun", "label": "阿里云盘"},
			{"type": "115", "label": "115 网盘"},
			{"type": "guangya", "label": "光鸭云盘"},
		},
		"scrape_types": []utils.H{
			{"type": "tmdb", "label": "TheMovieDB"},
			{"type": "tvdb", "label": "TheTvDB"},
			{"type": "stash", "label": "自定义刮削源 (Stash CommunityScrapers)"},
		},
		"subtitle_types": []utils.H{
			{"type": "thunder", "label": "Thunder"},
			{"type": "subtitlecat", "label": "Subtitle Cat"},
			{"type": "custom", "label": "自定义字幕源"},
		},
		"translate_types": []utils.H{
			{"type": "google", "label": "Google 翻译"},
			{"type": "microsoft", "label": "微软翻译"},
			{"type": "baidu", "label": "百度翻译"},
			{"type": "youdao", "label": "有道翻译"},
			{"type": "ai", "label": "AI 翻译 (OpenAI 兼容)"},
		},
	})
}

// ---------- 认证 ----------

func (s *Server) hasAdmin() (bool, error) {
	var count int64
	if err := s.db.Model(&model.User{}).Where("role = ?", "admin").Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Server) setupStatus(c *app.RequestContext) {
	initialized, err := s.hasAdmin()
	if err != nil {
		fail(c, consts.StatusInternalServerError, "检查系统初始化状态失败")
		return
	}
	ok(c, utils.H{"initialized": initialized})
}

func (s *Server) setup(c *app.RequestContext) {
	s.setupMu.Lock()
	defer s.setupMu.Unlock()

	var req struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if err := bindJSON(c, &req); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	initialized, err := s.hasAdmin()
	if err != nil {
		fail(c, consts.StatusInternalServerError, "检查系统初始化状态失败")
		return
	}
	if initialized {
		fail(c, consts.StatusConflict, "系统已初始化，请直接登录")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 3 {
		fail(c, consts.StatusBadRequest, "用户名至少 3 个字符")
		return
	}
	if len(req.Password) < 6 {
		fail(c, consts.StatusBadRequest, "密码至少 6 个字符")
		return
	}
	if len(req.Password) > 72 {
		fail(c, consts.StatusBadRequest, "密码不能超过 72 个字符")
		return
	}
	var exists int64
	s.db.Model(&model.User{}).Where("username = ?", req.Username).Count(&exists)
	if exists > 0 {
		fail(c, consts.StatusConflict, "用户名已被占用")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		fail(c, consts.StatusInternalServerError, "密码加密失败")
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = "管理员"
	}
	user := model.User{Username: req.Username, PasswordHash: hash, DisplayName: displayName, Role: "admin"}
	if err := s.db.Create(&user).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建管理员失败")
		return
	}
	token, err := auth.SignToken(s.cfg.JWTSecret, s.cfg.TokenTTL, user.ID, user.Username, user.Role)
	if err != nil {
		fail(c, consts.StatusInternalServerError, "生成访问令牌失败")
		return
	}
	ok(c, utils.H{"token": token, "user": s.toUserDTO(user)})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type userDTO struct {
	ID          uint   `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	CreatedAt   any    `json:"created_at"`
	LibraryIDs  []uint `json:"library_ids"`
}

func (s *Server) toUserDTO(user model.User) userDTO {
	ids := s.userLibraryIDs(user.ID)
	if ids == nil {
		ids = []uint{}
	}
	return userDTO{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		CreatedAt:   user.CreatedAt,
		LibraryIDs:  ids,
	}
}

func (s *Server) login(c *app.RequestContext) {
	var req loginRequest
	if err := bindJSON(c, &req); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	var user model.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		fail(c, consts.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		fail(c, consts.StatusUnauthorized, "用户名或密码错误")
		return
	}
	token, err := auth.SignToken(s.cfg.JWTSecret, s.cfg.TokenTTL, user.ID, user.Username, user.Role)
	if err != nil {
		fail(c, consts.StatusInternalServerError, "生成访问令牌失败")
		return
	}
	ok(c, utils.H{"token": token, "user": s.toUserDTO(user)})
}

func (s *Server) register(c *app.RequestContext) {
	var req struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if err := bindJSON(c, &req); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	initialized, err := s.hasAdmin()
	if err != nil {
		fail(c, consts.StatusInternalServerError, "检查系统初始化状态失败")
		return
	}
	if !initialized {
		fail(c, consts.StatusConflict, "请先初始化管理员账号")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 3 {
		fail(c, consts.StatusBadRequest, "用户名至少 3 个字符")
		return
	}
	if len(req.Password) < 6 {
		fail(c, consts.StatusBadRequest, "密码至少 6 个字符")
		return
	}
	var exists int64
	s.db.Model(&model.User{}).Where("username = ?", req.Username).Count(&exists)
	if exists > 0 {
		fail(c, consts.StatusConflict, "用户名已被占用")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		fail(c, consts.StatusInternalServerError, "密码加密失败")
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = req.Username
	}
	user := model.User{Username: req.Username, PasswordHash: hash, DisplayName: req.DisplayName, Role: "user"}
	if err := s.db.Create(&user).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建用户失败")
		return
	}
	token, _ := auth.SignToken(s.cfg.JWTSecret, s.cfg.TokenTTL, user.ID, user.Username, user.Role)
	ok(c, utils.H{"token": token, "user": s.toUserDTO(user)})
}

func (s *Server) me(c *app.RequestContext) {
	user := currentUser(c)
	ok(c, s.toUserDTO(*user))
}

func (s *Server) changePassword(c *app.RequestContext) {
	user := currentUser(c)
	if user == nil {
		fail(c, consts.StatusUnauthorized, "未登录")
		return
	}
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := bindJSON(c, &req); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if len(req.NewPassword) < 6 {
		fail(c, consts.StatusBadRequest, "新密码至少 6 个字符")
		return
	}
	if len(req.NewPassword) > 72 {
		fail(c, consts.StatusBadRequest, "新密码不能超过 72 个字符")
		return
	}
	var record model.User
	if err := s.db.First(&record, user.ID).Error; err != nil {
		fail(c, consts.StatusNotFound, "用户不存在")
		return
	}
	if !auth.CheckPassword(record.PasswordHash, req.OldPassword) {
		fail(c, consts.StatusBadRequest, "当前密码不正确")
		return
	}
	if req.NewPassword == req.OldPassword {
		fail(c, consts.StatusBadRequest, "新密码不能与当前密码相同")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		fail(c, consts.StatusInternalServerError, "密码加密失败")
		return
	}
	if err := s.db.Model(&record).Update("password_hash", hash).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "修改密码失败")
		return
	}
	ok(c, utils.H{"changed": true})
}

// ---------- 概览 ----------

type mediaLibrarySummary struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

func (s *Server) statsSummary(c *app.RequestContext) {
	user := currentUser(c)
	libraryIDs, all := s.accessibleLibraryIDs(user)
	if !all && len(libraryIDs) == 0 {
		ok(c, utils.H{"all": 0, "favorites": 0, "movies": 0, "tv": 0, "other": 0, "libraries": []mediaLibrarySummary{}})
		return
	}

	movieQuery := s.db.Model(&model.Movie{})
	seriesQuery := s.db.Model(&model.Series{})
	favoriteMovieQuery := s.db.Model(&model.Movie{}).Where("favorite = ?", true)
	favoriteSeriesQuery := s.db.Model(&model.Series{}).Where("favorite = ?", true)
	if !all {
		movieQuery = movieQuery.Where("library_id IN ?", libraryIDs)
		seriesQuery = seriesQuery.Where("library_id IN ?", libraryIDs)
		favoriteMovieQuery = favoriteMovieQuery.Where("library_id IN ?", libraryIDs)
		favoriteSeriesQuery = favoriteSeriesQuery.Where("library_id IN ?", libraryIDs)
	}

	var movies, tvEpisodes, other, series, favoriteMovies, favoriteSeries, favoriteActors int64
	if err := movieQuery.Where("media_type = ?", "movie").Count(&movies).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "统计电影数量失败")
		return
	}
	if err := movieQuery.Where("media_type = ?", "tv").Count(&tvEpisodes).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "统计电视剧单集数量失败")
		return
	}
	if err := movieQuery.Where("media_type <> ? AND media_type <> ?", "movie", "tv").Count(&other).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "统计其他媒体数量失败")
		return
	}
	if err := seriesQuery.Count(&series).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "统计电视剧数量失败")
		return
	}
	if err := favoriteMovieQuery.Count(&favoriteMovies).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "统计收藏数量失败")
		return
	}
	if err := favoriteSeriesQuery.Count(&favoriteSeries).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "统计收藏数量失败")
		return
	}

	libraries := make([]mediaLibrarySummary, 0)
	libraryQuery := s.db.Model(&model.Library{}).Order("id ASC")
	if !all {
		libraryQuery = libraryQuery.Where("id IN ?", libraryIDs)
	}
	var records []model.Library
	if err := libraryQuery.Find(&records).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "读取媒体库失败")
		return
	}
	for _, library := range records {
		var movieCount, seriesCount int64
		if err := s.db.Model(&model.Movie{}).Where("library_id = ?", library.ID).Count(&movieCount).Error; err != nil {
			fail(c, consts.StatusInternalServerError, "统计媒体库数量失败")
			return
		}
		if err := s.db.Model(&model.Series{}).Where("library_id = ?", library.ID).Count(&seriesCount).Error; err != nil {
			fail(c, consts.StatusInternalServerError, "统计媒体库数量失败")
			return
		}
		libraries = append(libraries, mediaLibrarySummary{ID: library.ID, Name: library.Name, Count: movieCount + seriesCount})
	}

	if err := s.db.Model(&model.Actor{}).Where("favorite = ?", true).Count(&favoriteActors).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "统计收藏演员数量失败")
		return
	}
	tv := tvEpisodes + series
	ok(c, utils.H{
		"all": movies + tv + other, "favorites": favoriteMovies + favoriteSeries + favoriteActors,
		"movies": movies, "tv": tv, "other": other, "libraries": libraries,
	})
}

func (s *Server) stats(c *app.RequestContext) {
	user := currentUser(c)
	ids, all := s.accessibleLibraryIDs(user)

	movieQuery := s.db.Model(&model.Movie{}).Where("media_type <> ?", "tv")
	episodeQuery := s.db.Model(&model.Movie{}).Where("media_type = ?", "tv")
	seriesQuery := s.db.Model(&model.Series{})
	libraryQuery := s.db.Model(&model.Library{})
	if !all {
		if len(ids) == 0 {
			ok(c, utils.H{
				"movies": 0, "episodes": 0, "series": 0, "actors": 0, "categories": 0, "libraries": 0, "storages": 0,
				"unscraped": 0, "subtitles": 0, "collections": 0, "recent": []movieDTO{}, "storage_types": 0,
			})
			return
		}
		movieQuery = movieQuery.Where("library_id IN ?", ids)
		episodeQuery = episodeQuery.Where("library_id IN ?", ids)
		seriesQuery = seriesQuery.Where("library_id IN ?", ids)
		libraryQuery = libraryQuery.Where("id IN ?", ids)
	}
	var movieCount, episodeCount, seriesCount, unscraped, subtitleCount, libraryCount, actorCount, categoryCount, storageCount, collectionCount int64
	movieQuery.Count(&movieCount)
	episodeQuery.Count(&episodeCount)
	seriesQuery.Count(&seriesCount)
	unscrapedQuery := s.db.Model(&model.Movie{}).Where("scrape_source_id = '' OR scrape_source_id IS NULL")
	if !all {
		unscrapedQuery = unscrapedQuery.Where("library_id IN ?", ids)
	}
	unscrapedQuery.Count(&unscraped)

	subtitleQuery := s.db.Model(&model.Subtitle{})
	if !all {
		subtitleQuery = subtitleQuery.Where("movie_id IN (?)", s.db.Model(&model.Movie{}).Select("id").Where("library_id IN ?", ids))
	}
	subtitleQuery.Count(&subtitleCount)

	libraryQuery.Count(&libraryCount)
	s.db.Model(&model.Actor{}).Count(&actorCount)
	s.db.Model(&model.Category{}).Count(&categoryCount)
	if all {
		s.db.Model(&model.Storage{}).Count(&storageCount)
	} else {
		s.db.Model(&model.Storage{}).Where("id IN (?)", s.db.Model(&model.Library{}).Select("storage_id").Where("id IN ?", ids)).Count(&storageCount)
	}
	collectionQuery := s.db.Model(&model.Movie{}).Where("collection_id <> 0")
	if !all {
		collectionQuery = collectionQuery.Where("library_id IN ?", ids)
	}
	collectionQuery.Select("COUNT(DISTINCT collection_id)").Scan(&collectionCount)

	recentQuery := s.db.Model(&model.Movie{}).Order("created_at DESC").Limit(8)
	if !all {
		recentQuery = recentQuery.Where("library_id IN ?", ids)
	}
	var recentMovies []model.Movie
	recentQuery.Find(&recentMovies)
	recent := make([]movieDTO, 0, len(recentMovies))
	for _, movie := range recentMovies {
		recent = append(recent, s.buildMovieDTO(movie, false))
	}
	ok(c, utils.H{
		"movies":      movieCount,
		"episodes":    episodeCount,
		"series":      seriesCount,
		"actors":      actorCount,
		"categories":  categoryCount,
		"libraries":   libraryCount,
		"storages":    storageCount,
		"unscraped":   unscraped,
		"subtitles":   subtitleCount,
		"collections": collectionCount,
		"recent":      recent,
	})
}
