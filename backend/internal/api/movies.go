package api

import (
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"atana/internal/model"
	"atana/internal/providers"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type actorDTO struct {
	ActorID      uint   `json:"actor_id"`
	NameCN       string `json:"name_cn"`
	NameOriginal string `json:"name_original"`
	Avatar       string `json:"avatar"`
	Character    string `json:"character"`
	Job          string `json:"job"`
}

type categoryDTO struct {
	ID          uint   `json:"id"`
	RawName     string `json:"raw_name"`
	DisplayName string `json:"display_name"`
	Visible     bool   `json:"visible"`
	MovieCount  int64  `json:"movie_count,omitempty"`
}

type movieDTO struct {
	model.Movie
	LibraryName    string           `json:"library_name"`
	CollectionName string           `json:"collection_name"`
	Actors         []actorDTO       `json:"actors"`
	Categories     []categoryDTO    `json:"categories"`
	Subtitles      []model.Subtitle `json:"subtitles,omitempty"`
	HasFile        bool             `json:"has_file"`
}

func (s *Server) buildMovieDTO(movie model.Movie, withSubtitles bool) movieDTO {
	dto := movieDTO{
		Movie:   movie,
		Actors:  []actorDTO{},
		HasFile: strings.TrimSpace(movie.FilePath) != "",
	}
	var library model.Library
	if err := s.db.Select("name").First(&library, movie.LibraryID).Error; err == nil {
		dto.LibraryName = library.Name
	}
	if movie.CollectionID != 0 {
		var collection model.Collection
		if err := s.db.Select("name").First(&collection, movie.CollectionID).Error; err == nil {
			dto.CollectionName = collection.Name
		}
	}
	var links []model.MovieActor
	s.db.Where("movie_id = ?", movie.ID).Order("`order` ASC, id ASC").Find(&links)
	if len(links) > 0 {
		actorIDs := make([]uint, 0, len(links))
		for _, link := range links {
			actorIDs = append(actorIDs, link.ActorID)
		}
		var actors []model.Actor
		s.db.Where("id IN ?", actorIDs).Find(&actors)
		actorMap := make(map[uint]model.Actor, len(actors))
		for _, actor := range actors {
			actorMap[actor.ID] = actor
		}
		for _, link := range links {
			actor := actorMap[link.ActorID]
			dto.Actors = append(dto.Actors, actorDTO{
				ActorID:      link.ActorID,
				NameCN:       actor.NameCN,
				NameOriginal: actor.NameOriginal,
				Avatar:       actor.Avatar,
				Character:    link.Character,
				Job:          link.Job,
			})
		}
		// 演职人员排序：导演优先，演员其次，其余职位排末尾，同组内保持原有顺序。
		sort.SliceStable(dto.Actors, func(i, j int) bool {
			return actorJobRank(dto.Actors[i].Job) < actorJobRank(dto.Actors[j].Job)
		})
	}
	var categories []model.Category
	s.db.Raw("SELECT c.* FROM categories c INNER JOIN movie_categories mc ON mc.category_id = c.id WHERE mc.movie_id = ? ORDER BY c.id ASC", movie.ID).Scan(&categories)
	for _, category := range categories {
		dto.Categories = append(dto.Categories, categoryDTO{
			ID: category.ID, RawName: category.RawName, DisplayName: category.DisplayName, Visible: category.Visible,
		})
	}
	if dto.Categories == nil {
		dto.Categories = []categoryDTO{}
	}
	if withSubtitles {
		var subtitles []model.Subtitle
		s.db.Where("movie_id = ?", movie.ID).Order("id DESC").Find(&subtitles)
		if subtitles == nil {
			subtitles = []model.Subtitle{}
		}
		dto.Subtitles = subtitles
	}
	return dto
}

// actorJobRank 返回演职人员职位排序权重，数值越小越靠前。
func actorJobRank(job string) int {
	switch strings.TrimSpace(job) {
	case "导演":
		return 0
	case "演员", "":
		return 1
	default:
		return 2
	}
}

func (s *Server) movieAccessible(user *model.User, movie *model.Movie) bool {
	return s.canAccessLibrary(user, movie.LibraryID)
}

// ---------- 列表与增删改 ----------

func (s *Server) listMovies(c *app.RequestContext) {
	user := currentUser(c)
	ids, all := s.accessibleLibraryIDs(user)
	query := s.db.Model(&model.Movie{})
	if !all {
		if len(ids) == 0 {
			ok(c, utils.H{"items": []movieDTO{}, "total": 0, "page": 1, "page_size": 24})
			return
		}
		query = query.Where("library_id IN ?", ids)
	}
	if libraryID := queryUint(c, "library_id"); libraryID > 0 {
		if !all && !s.canAccessLibrary(user, libraryID) {
			fail(c, consts.StatusForbidden, "无权访问该媒体库")
			return
		}
		query = query.Where("library_id = ?", libraryID)
	}
	// 默认只列出影片；分类导航可请求全部媒体或仅其他类型。
	switch strings.ToLower(strings.TrimSpace(c.Query("media_type"))) {
	case "tv", "episode":
		query = query.Where("media_type = ?", "tv")
	case "all":
	case "other":
		query = query.Where("media_type <> ? AND media_type <> ?", "tv", "movie")
	default:
		query = query.Where("media_type <> ?", "tv")
	}
	if keyword := strings.TrimSpace(c.Query("query")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR original_title LIKE ? OR code LIKE ?", like, like, like)
	}
	if categoryID := queryUint(c, "category_id"); categoryID > 0 {
		sub := s.db.Model(&model.MovieCategory{}).Select("movie_id").Where("category_id = ?", categoryID)
		query = query.Where("id IN (?)", sub)
	}
	if actorID := queryUint(c, "actor_id"); actorID > 0 {
		sub := s.db.Model(&model.MovieActor{}).Select("movie_id").Where("actor_id = ?", actorID)
		query = query.Where("id IN (?)", sub)
	}
	if collectionID := queryUint(c, "collection_id"); collectionID > 0 {
		query = query.Where("collection_id = ?", collectionID)
	}
	if country := strings.TrimSpace(c.Query("country")); country != "" {
		query = query.Where("country = ?", country)
	}
	switch strings.ToLower(c.Query("scraped")) {
	case "yes", "true", "1":
		query = query.Where("scrape_source_id IS NOT NULL AND scrape_source_id <> ''")
	case "no", "false", "0":
		query = query.Where("scrape_source_id IS NULL OR scrape_source_id = ''")
	}
	if resolution := strings.TrimSpace(c.Query("resolution")); resolution != "" {
		query = query.Where("resolution = ?", resolution)
	}
	if videoRange := strings.TrimSpace(c.Query("video_range")); videoRange != "" {
		query = query.Where("video_range = ?", videoRange)
	}
	if audioSpec := strings.TrimSpace(c.Query("audio_spec")); audioSpec != "" {
		query = query.Where("audio_spec = ?", audioSpec)
	}
	if year := strings.TrimSpace(c.Query("year")); year != "" {
		query = query.Where("release_date LIKE ?", year+"%")
	}
	switch strings.ToLower(strings.TrimSpace(c.Query("watched"))) {
	case "yes", "true", "1":
		query = query.Where("watched = ?", true)
	case "no", "false", "0":
		query = query.Where("watched = ?", false)
	}
	switch strings.ToLower(strings.TrimSpace(c.Query("favorite"))) {
	case "yes", "true", "1":
		query = query.Where("favorite = ?", true)
	case "no", "false", "0":
		query = query.Where("favorite = ?", false)
	}

	sortField := "created_at"
	switch strings.ToLower(c.Query("sort")) {
	case "date", "release_date":
		sortField = "release_date"
	case "score", "rating":
		sortField = "rating"
	case "title":
		sortField = "title"
	case "code":
		sortField = "code"
	case "updated":
		sortField = "updated_at"
	case "added":
		sortField = "created_at"
	}
	order := "DESC"
	if strings.EqualFold(c.Query("order"), "asc") {
		order = "ASC"
	}
	page := queryInt(c, "page", 1)
	if page < 1 {
		page = 1
	}
	pageSize := queryInt(c, "page_size", 24)
	if pageSize < 1 || pageSize > 100 {
		pageSize = 24
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "查询影片失败: "+err.Error())
		return
	}
	var movies []model.Movie
	query.Order(sortField + " " + order + ", id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&movies)
	items := make([]movieDTO, 0, len(movies))
	for _, movie := range movies {
		items = append(items, s.buildMovieDTO(movie, false))
	}
	ok(c, utils.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

// movieFacets 返回当前用户可见影片中出现过的国家与发行年份，供筛选面板生成选项。
func (s *Server) movieFacets(c *app.RequestContext) {
	user := currentUser(c)
	ids, all := s.accessibleLibraryIDs(user)
	if !all && len(ids) == 0 {
		ok(c, utils.H{"countries": []string{}, "years": []string{}})
		return
	}
	scope := func() *gorm.DB {
		query := s.db.Model(&model.Movie{}).Where("media_type <> ?", "tv")
		if !all {
			query = query.Where("library_id IN ?", ids)
		}
		return query
	}
	countries := make([]string, 0)
	scope().Where("country <> ''").Distinct().Order("country ASC").Pluck("country", &countries)
	var dates []string
	scope().Where("release_date <> ''").Distinct().Pluck("release_date", &dates)
	yearSet := map[string]bool{}
	for _, date := range dates {
		if len(date) < 4 {
			continue
		}
		year := date[:4]
		if value, err := strconv.Atoi(year); err == nil && value >= 1800 && value <= 2200 {
			yearSet[year] = true
		}
	}
	years := make([]string, 0, len(yearSet))
	for year := range yearSet {
		years = append(years, year)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(years)))
	ok(c, utils.H{"countries": countries, "years": years})
}

func (s *Server) getMovie(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	if !s.movieAccessible(currentUser(c), &movie) {
		fail(c, consts.StatusForbidden, "无权访问该影片")
		return
	}
	ok(c, s.buildMovieDTO(movie, true))
}

// setMovieFlag 切换影片的布尔状态字段（已观看 / 收藏），供两个轻量接口复用。
func (s *Server) setMovieFlag(c *app.RequestContext, field string) {
	user := currentUser(c)
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	if !s.movieAccessible(user, &movie) {
		fail(c, consts.StatusForbidden, "无权修改该影片")
		return
	}
	var req map[string]*bool
	if err := bindJSON(c, &req); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	value, exists := req[field]
	if !exists || value == nil {
		fail(c, consts.StatusBadRequest, "缺少参数: "+field)
		return
	}
	updates := map[string]any{field: *value}
	if field == "watched" {
		movie.Watched = *value
	} else {
		movie.Favorite = *value
		if *value {
			now := time.Now()
			movie.FavoritedAt = &now
			updates["favorited_at"] = &now
		} else {
			movie.FavoritedAt = nil
			updates["favorited_at"] = nil
		}
	}
	if err := s.db.Model(&movie).Updates(updates).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存影片状态失败: "+err.Error())
		return
	}
	ok(c, s.buildMovieDTO(movie, true))
}

func (s *Server) setMovieWatched(c *app.RequestContext) {
	s.setMovieFlag(c, "watched")
}

func (s *Server) setMovieFavorite(c *app.RequestContext) {
	s.setMovieFlag(c, "favorite")
}

type playbackProgressInput struct {
	Position         float64 `json:"position"`
	Duration         float64 `json:"duration"`
	Status           string  `json:"status"`
	SubtitleTrack    string  `json:"subtitle_track"`
	AudioStreamIndex *int    `json:"audio_stream_index"`
}

func (s *Server) getMovieProgress(c *app.RequestContext) {
	user := currentUser(c)
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	if !s.movieAccessible(user, &movie) {
		fail(c, consts.StatusForbidden, "无权访问该影片")
		return
	}
	var progress model.PlaybackProgress
	if err := s.db.Where("user_id = ? AND movie_id = ?", user.ID, movie.ID).First(&progress).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			ok(c, nil)
			return
		}
		fail(c, consts.StatusInternalServerError, "读取播放进度失败: "+err.Error())
		return
	}
	ok(c, progress)
}

func (s *Server) saveMovieProgress(c *app.RequestContext) {
	user := currentUser(c)
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	if !s.movieAccessible(user, &movie) {
		fail(c, consts.StatusForbidden, "无权修改该影片的播放进度")
		return
	}
	var input playbackProgressInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if input.Position < 0 || input.Duration < 0 {
		fail(c, consts.StatusBadRequest, "播放进度不能为负数")
		return
	}
	if input.Status != "playing" && input.Status != "paused" && input.Status != "completed" {
		fail(c, consts.StatusBadRequest, "无效的播放状态")
		return
	}
	var progress model.PlaybackProgress
	result := s.db.Where("user_id = ? AND movie_id = ?", user.ID, movie.ID).First(&progress)
	if result.Error != nil && result.Error != gorm.ErrRecordNotFound {
		fail(c, consts.StatusInternalServerError, "读取播放进度失败: "+result.Error.Error())
		return
	}
	progress.UserID = user.ID
	progress.MovieID = movie.ID
	progress.Position = input.Position
	progress.Duration = input.Duration
	progress.Status = input.Status
	progress.SubtitleTrack = input.SubtitleTrack
	progress.AudioStreamIndex = input.AudioStreamIndex
	if result.Error == gorm.ErrRecordNotFound {
		if err := s.db.Create(&progress).Error; err != nil {
			fail(c, consts.StatusInternalServerError, "保存播放进度失败: "+err.Error())
			return
		}
	} else if err := s.db.Save(&progress).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存播放进度失败: "+err.Error())
		return
	}
	ok(c, progress)
}

type movieActorInput struct {
	ActorID      uint   `json:"actor_id"`
	NameCN       string `json:"name_cn"`
	NameOriginal string `json:"name_original"`
	Avatar       string `json:"avatar"`
	Character    string `json:"character"`
	Job          string `json:"job"`
}

type movieInput struct {
	LibraryID       uint              `json:"library_id"`
	Title           string            `json:"title"`
	OriginalTitle   string            `json:"original_title"`
	Code            string            `json:"code"`
	Cover           string            `json:"cover"`
	Backdrop        string            `json:"backdrop"`
	Logo            string            `json:"logo"`
	Overview        string            `json:"overview"`
	Rating          float64           `json:"rating"`
	ReleaseDate     string            `json:"release_date"`
	Country         string            `json:"country"`
	Certification   string            `json:"certification"`
	ScrapeSource    string            `json:"scrape_source"`
	ScrapeSourceID  string            `json:"scrape_source_id"`
	ScrapeSourceURL string            `json:"scrape_source_url"`
	FilePath        string            `json:"file_path"`
	CategoryIDs     []uint            `json:"category_ids"`
	CategoryNames   []string          `json:"category_names"`
	Actors          []movieActorInput `json:"actors"`
}

func (s *Server) applyMovieInput(movie *model.Movie, input movieInput) error {
	movie.LibraryID = input.LibraryID
	movie.Title = strings.TrimSpace(input.Title)
	movie.OriginalTitle = strings.TrimSpace(input.OriginalTitle)
	movie.Code = strings.TrimSpace(input.Code)
	movie.Cover = strings.TrimSpace(input.Cover)
	movie.Backdrop = strings.TrimSpace(input.Backdrop)
	movie.Logo = strings.TrimSpace(input.Logo)
	movie.Overview = input.Overview
	movie.Rating = input.Rating
	movie.ReleaseDate = strings.TrimSpace(input.ReleaseDate)
	movie.Country = strings.TrimSpace(input.Country)
	movie.Certification = strings.TrimSpace(input.Certification)
	movie.ScrapeSource = strings.TrimSpace(input.ScrapeSource)
	movie.ScrapeSourceID = strings.TrimSpace(input.ScrapeSourceID)
	movie.ScrapeSourceURL = strings.TrimSpace(input.ScrapeSourceURL)
	movie.FilePath = strings.TrimSpace(input.FilePath)
	return nil
}

func (s *Server) replaceMovieCategories(movieID uint, categoryIDs []uint, categoryNames []string) error {
	if err := s.db.Where("movie_id = ?", movieID).Delete(&model.MovieCategory{}).Error; err != nil {
		return err
	}
	seen := map[uint]bool{}
	link := func(categoryID uint) error {
		if seen[categoryID] {
			return nil
		}
		seen[categoryID] = true
		return s.db.Create(&model.MovieCategory{MovieID: movieID, CategoryID: categoryID}).Error
	}
	for _, categoryID := range categoryIDs {
		var category model.Category
		if err := s.db.First(&category, categoryID).Error; err != nil {
			continue
		}
		if err := link(category.ID); err != nil {
			return err
		}
	}
	for _, rawName := range categoryNames {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		var category model.Category
		// 刮削标签可能是英文原名，也可能是本地化名称，两者都尝试匹配已有分类，避免产生重复分类。
		err := s.db.Where("raw_name = ? OR display_name = ? OR LOWER(raw_name) = LOWER(?)", name, name, name).First(&category).Error
		if err != nil {
			category = model.Category{RawName: name, DisplayName: name, Visible: true}
			if err := s.db.Create(&category).Error; err != nil {
				return err
			}
		}
		if err := link(category.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) replaceMovieActors(movieID uint, inputs []movieActorInput) error {
	if err := s.db.Where("movie_id = ?", movieID).Delete(&model.MovieActor{}).Error; err != nil {
		return err
	}
	for index, input := range inputs {
		nameCN := strings.TrimSpace(input.NameCN)
		nameOriginal := strings.TrimSpace(input.NameOriginal)
		if input.ActorID == 0 && nameCN == "" && nameOriginal == "" {
			continue
		}
		var actor model.Actor
		found := false
		if input.ActorID != 0 {
			if err := s.db.First(&actor, input.ActorID).Error; err == nil {
				found = true
			}
		}
		if !found && nameCN != "" {
			if err := s.db.Where("name_cn = ?", nameCN).First(&actor).Error; err == nil {
				found = true
			}
		}
		if !found && nameOriginal != "" {
			if err := s.db.Where("name_original = ?", nameOriginal).First(&actor).Error; err == nil {
				found = true
			}
		}
		if !found {
			actor = model.Actor{NameCN: nameCN, NameOriginal: nameOriginal, Avatar: strings.TrimSpace(input.Avatar)}
			if actor.NameCN == "" {
				actor.NameCN = actor.NameOriginal
			}
			if actor.NameOriginal == "" {
				actor.NameOriginal = actor.NameCN
			}
			if err := s.db.Create(&actor).Error; err != nil {
				return err
			}
		} else if actor.Avatar == "" && strings.TrimSpace(input.Avatar) != "" {
			actor.Avatar = strings.TrimSpace(input.Avatar)
			s.db.Save(&actor)
		}
		link := model.MovieActor{
			MovieID:   movieID,
			ActorID:   actor.ID,
			Character: strings.TrimSpace(input.Character),
			Job:       strings.TrimSpace(input.Job),
			Order:     index,
		}
		if link.Job == "" {
			link.Job = "演员"
		}
		if err := s.db.Create(&link).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) updateMovie(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	var input movieInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Title) == "" {
		fail(c, consts.StatusBadRequest, "片名不能为空")
		return
	}
	if input.LibraryID == 0 {
		input.LibraryID = movie.LibraryID
	}
	if err := s.applyMovieInput(&movie, input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if err := s.db.Save(&movie).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存影片失败: "+err.Error())
		return
	}
	if input.CategoryIDs != nil || input.CategoryNames != nil {
		_ = s.replaceMovieCategories(movie.ID, input.CategoryIDs, input.CategoryNames)
	}
	if input.Actors != nil {
		_ = s.replaceMovieActors(movie.ID, input.Actors)
	}
	ok(c, s.buildMovieDTO(movie, true))
}

// removedFilePathHash 生成媒体库内文件路径的哈希，用于已移除文件表的唯一约束。
func removedFilePathHash(libraryID uint, filePath string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(strconv.FormatUint(uint64(libraryID), 10)+":"+filePath)))
}

// recordRemovedFile 记录从媒体库移除但保留在存储中的文件，扫描时据此跳过。
func (s *Server) recordRemovedFile(libraryID uint, filePath string) {
	record := model.RemovedFile{LibraryID: libraryID, FilePath: filePath}
	record.PathHash = removedFilePathHash(libraryID, filePath)
	s.db.Where("path_hash = ?", record.PathHash).FirstOrCreate(&record)
}

// deleteMovieFile 通过媒体库绑定的存储删除影片的视频文件。
func (s *Server) deleteMovieFile(movie *model.Movie) error {
	var library model.Library
	if err := s.db.First(&library, movie.LibraryID).Error; err != nil {
		return fmt.Errorf("影片所属媒体库不存在")
	}
	adapter, err := s.loadAdapterForLibrary(&library)
	if err != nil {
		return err
	}
	deleter, ok := adapter.(providers.StorageFileDeleter)
	if !ok {
		return fmt.Errorf("当前存储类型不支持删除文件，请手动删除")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := deleter.Delete(ctx, movie.FilePath); err != nil {
		return fmt.Errorf("删除视频文件失败: %w", err)
	}
	return nil
}

// deleteMovieRecords 删除影片及其关联的字幕、演员、分类关系与字幕文件，供删除影片与扫描清理复用。
func (s *Server) deleteMovieRecords(movie *model.Movie) {
	var subtitles []model.Subtitle
	s.db.Where("movie_id = ?", movie.ID).Find(&subtitles)
	for _, subtitle := range subtitles {
		if subtitle.FilePath != "" {
			_ = os.Remove(subtitle.FilePath)
		}
	}
	s.db.Where("movie_id = ?", movie.ID).Delete(&model.Subtitle{})
	s.db.Where("movie_id = ?", movie.ID).Delete(&model.MovieActor{})
	s.db.Where("movie_id = ?", movie.ID).Delete(&model.MovieCategory{})
	s.db.Delete(movie)
}

func (s *Server) deleteMovie(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	// delete_file 为 true 时连同视频文件一起删除，否则仅从媒体库移除并保留文件。
	deleteFile := false
	switch strings.ToLower(strings.TrimSpace(c.Query("delete_file"))) {
	case "true", "1", "yes":
		deleteFile = true
	}
	filePath := strings.TrimSpace(movie.FilePath)
	fileDeleted := false
	if deleteFile && filePath != "" {
		if err := s.deleteMovieFile(&movie); err != nil {
			fail(c, consts.StatusBadGateway, err.Error())
			return
		}
		fileDeleted = true
	}
	if filePath != "" {
		if fileDeleted {
			s.db.Where("path_hash = ?", removedFilePathHash(movie.LibraryID, filePath)).Delete(&model.RemovedFile{})
		} else {
			// 仅从媒体库移除时记录排除项，防止下次扫描媒体库时重新导入。
			s.recordRemovedFile(movie.LibraryID, filePath)
		}
	}
	s.deleteMovieRecords(&movie)
	ok(c, utils.H{"deleted": true, "file_deleted": fileDeleted})
}

// ---------- 刮削 ----------

func (s *Server) pickScrapeSource(movie *model.Movie, sourceID uint) (*model.ScrapeSource, error) {
	if movie == nil {
		return s.pickScrapeSourceForLibrary(0, sourceID)
	}
	return s.pickScrapeSourceForLibrary(movie.LibraryID, sourceID)
}

// pickScrapeSourceForLibrary 按指定源、媒体库默认源或启用优先级选择刮削源。
func (s *Server) pickScrapeSourceForLibrary(libraryID uint, sourceID uint) (*model.ScrapeSource, error) {
	var source model.ScrapeSource
	if sourceID != 0 {
		if err := s.db.First(&source, sourceID).Error; err != nil {
			return nil, fmt.Errorf("指定的刮削源不存在")
		}
		return &source, nil
	}
	if libraryID != 0 {
		var library model.Library
		if err := s.db.First(&library, libraryID).Error; err == nil && library.ScrapeSourceID != 0 {
			if err := s.db.First(&source, library.ScrapeSourceID).Error; err == nil {
				return &source, nil
			}
		}
	}
	if err := s.db.Where("enabled = ?", true).Order("priority ASC, id ASC").First(&source).Error; err != nil {
		return nil, fmt.Errorf("没有启用的刮削源，请先在刮削源中添加并启用")
	}
	return &source, nil
}

func buildScrapeQuery(movie *model.Movie, override string) providers.ScrapeQuery {
	query := providers.ScrapeQuery{Code: movie.Code, SourceURL: movie.ScrapeSourceURL}
	query.Title = movie.OriginalTitle
	if query.Title == "" {
		query.Title = movie.Title
	}
	if len(movie.ReleaseDate) >= 4 {
		query.Year = movie.ReleaseDate[:4]
	}
	if strings.TrimSpace(override) != "" {
		query.Title = strings.TrimSpace(override)
	}
	// 剧集单集使用电视剧接口，并带上季集号以获取单集详情。
	if movie.MediaType == "tv" {
		query.MediaType = "tv"
		query.Season = movie.SeasonNumber
		query.Episode = movie.EpisodeNumber
	}
	return query
}

// searchMovieScrape 先返回刮削源的候选结果列表，用户选择后再应用。
func (s *Server) searchMovieScrape(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	var req struct {
		SourceID uint   `json:"source_id"`
		Query    string `json:"query"`
	}
	_ = bindJSON(c, &req)
	source, err := s.pickScrapeSource(&movie, req.SourceID)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	scraper, err := providers.BuildScraper(*source)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	items, err := scraper.Search(ctx, buildScrapeQuery(&movie, req.Query))
	if err != nil {
		fail(c, consts.StatusBadGateway, err.Error())
		return
	}
	if items == nil {
		items = []providers.ScrapeCandidate{}
	}
	ok(c, utils.H{"items": items, "provider": source.Name, "source_id": source.ID})
}

func (s *Server) scrapeMovie(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	var req struct {
		SourceID    uint   `json:"source_id"`
		Query       string `json:"query"`
		CandidateID string `json:"candidate_id"`
	}
	_ = bindJSON(c, &req)
	source, err := s.pickScrapeSource(&movie, req.SourceID)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	scraper, err := providers.BuildScraper(*source)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	query := buildScrapeQuery(&movie, req.Query)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var result *providers.ScrapeResult
	if candidateID := strings.TrimSpace(req.CandidateID); candidateID != "" {
		result, err = scraper.Fetch(ctx, query, candidateID)
	} else {
		// 未指定候选时不再盲取第一条，而是按片名与年份筛选可靠匹配。
		var items []providers.ScrapeCandidate
		items, err = scraper.Search(ctx, query)
		if err != nil {
			fail(c, consts.StatusBadGateway, err.Error())
			return
		}
		picked := providers.PickBestCandidate(items, query.Title, query.Year)
		if picked == nil {
			fail(c, consts.StatusNotFound, fmt.Sprintf("未找到与「%s」匹配的刮削结果，请先搜索并手动选择", query.Title))
			return
		}
		result, err = scraper.Fetch(ctx, query, picked.ID)
	}
	if err != nil {
		fail(c, consts.StatusBadGateway, err.Error())
		return
	}
	// 剧集单集的刮削结果需要同步写入所属剧集与季记录。
	if movie.MediaType == "tv" {
		if err := s.applyEpisodeScrapeResult(&movie, source, result); err != nil {
			fail(c, consts.StatusInternalServerError, err.Error())
			return
		}
		ok(c, utils.H{"movie": s.buildMovieDTO(movie, true), "provider": source.Name})
		return
	}
	if err := s.applyScrapeResult(&movie, source, result); err != nil {
		fail(c, consts.StatusInternalServerError, err.Error())
		return
	}
	ok(c, utils.H{"movie": s.buildMovieDTO(movie, true), "provider": source.Name})
}

// applyScrapeResult 将刮削结果写入影片、分类与演员关联，供手动刮削与自动刮削复用。
func (s *Server) applyScrapeResult(movie *model.Movie, source *model.ScrapeSource, result *providers.ScrapeResult) error {
	if result == nil {
		return fmt.Errorf("刮削结果为空")
	}
	if result.Title != "" {
		movie.Title = result.Title
	}
	if result.OriginalTitle != "" {
		movie.OriginalTitle = result.OriginalTitle
	}
	if result.Cover != "" {
		movie.Cover = result.Cover
	}
	if result.Backdrop != "" {
		movie.Backdrop = result.Backdrop
	}
	if result.Logo != "" {
		movie.Logo = result.Logo
	}
	if result.Overview != "" {
		movie.Overview = result.Overview
	}
	if result.Rating > 0 {
		movie.Rating = result.Rating
	}
	if result.ReleaseDate != "" {
		movie.ReleaseDate = result.ReleaseDate
	}
	if result.Country != "" {
		movie.Country = result.Country
	}
	if result.Certification != "" {
		movie.Certification = result.Certification
	}
	movie.ScrapeSource = source.Name
	movie.ScrapeSourceID = result.SourceID
	if movie.ScrapeSourceID == "" {
		movie.ScrapeSourceID = fmt.Sprintf("%s:%d", source.Type, movie.ID)
	}
	movie.ScrapeSourceURL = result.SourceURL
	if strings.TrimSpace(result.CollectionName) != "" {
		collection, err := s.findOrCreateCollection(source.Type, result)
		if err != nil {
			return fmt.Errorf("保存合集失败: %w", err)
		}
		if collection != nil {
			movie.CollectionID = collection.ID
		}
	} else if source.Type == "tmdb" {
		movie.CollectionID = 0
	}
	if err := s.db.Save(movie).Error; err != nil {
		return fmt.Errorf("保存刮削结果失败: %w", err)
	}
	if len(result.Genres) > 0 {
		if err := s.replaceMovieCategories(movie.ID, nil, result.Genres); err != nil {
			return fmt.Errorf("保存刮削分类失败: %w", err)
		}
	}
	if len(result.Actors) > 0 {
		inputs := make([]movieActorInput, 0, len(result.Actors))
		for _, actor := range result.Actors {
			inputs = append(inputs, movieActorInput{
				NameCN: actor.NameCN, NameOriginal: actor.NameOriginal, Avatar: actor.Avatar,
				Character: actor.Character, Job: actor.Job,
			})
		}
		if err := s.replaceMovieActors(movie.ID, inputs); err != nil {
			return fmt.Errorf("保存刮削演员失败: %w", err)
		}
	}
	return nil
}

// ---------- 翻译 ----------

func (s *Server) pickTranslator(providerID uint) (providers.Translator, *model.TranslateProvider, error) {
	var provider model.TranslateProvider
	if providerID != 0 {
		if err := s.db.First(&provider, providerID).Error; err != nil {
			return nil, nil, fmt.Errorf("指定的翻译服务不存在")
		}
	} else if err := s.db.Where("enabled = ?", true).Order("id ASC").First(&provider).Error; err != nil {
		return nil, nil, fmt.Errorf("没有启用的翻译服务，请先在翻译服务中配置")
	}
	translator, err := providers.BuildTranslator(provider)
	if err != nil {
		return nil, nil, err
	}
	return translator, &provider, nil
}

func (s *Server) translateMovie(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	var req struct {
		ProviderID uint   `json:"provider_id"`
		TargetLang string `json:"target_lang"`
	}
	_ = bindJSON(c, &req)
	target := strings.TrimSpace(req.TargetLang)
	if target == "" {
		target = "zh-CN"
	}
	translator, provider, err := s.pickTranslator(req.ProviderID)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	translated := map[string]string{}
	if strings.TrimSpace(movie.Title) != "" {
		if value, err := translator.Translate(ctx, movie.Title, "auto", target); err == nil && value != "" {
			translated["title"] = value
			movie.Title = value
		} else if err != nil {
			fail(c, consts.StatusBadGateway, "翻译片名失败: "+err.Error())
			return
		}
	}
	if strings.TrimSpace(movie.Overview) != "" {
		if value, err := translator.Translate(ctx, movie.Overview, "auto", target); err == nil && value != "" {
			translated["overview"] = value
			movie.Overview = value
		}
	}
	if err := s.db.Save(&movie).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存翻译结果失败: "+err.Error())
		return
	}
	// 同步翻译影片所属分类中尚未本地化的显示名。
	categoriesUpdated := 0
	var categories []model.Category
	s.db.Raw("SELECT c.* FROM categories c INNER JOIN movie_categories mc ON mc.category_id = c.id WHERE mc.movie_id = ?", movie.ID).Scan(&categories)
	for index, category := range categories {
		if category.DisplayName != "" && category.DisplayName != category.RawName {
			continue
		}
		value, err := translator.Translate(ctx, category.RawName, "auto", target)
		if err != nil || value == "" {
			continue
		}
		s.db.Model(&model.Category{}).Where("id = ?", category.ID).Update("display_name", value)
		categories[index].DisplayName = value
		categoriesUpdated++
	}
	ok(c, utils.H{
		"movie":              s.buildMovieDTO(movie, true),
		"provider":           provider.Name,
		"translated":         translated,
		"categories_updated": categoriesUpdated,
	})
}

func (s *Server) translateText(c *app.RequestContext) {
	var req struct {
		ProviderID uint     `json:"provider_id"`
		Texts      []string `json:"texts"`
		SourceLang string   `json:"source_lang"`
		TargetLang string   `json:"target_lang"`
	}
	if err := bindJSON(c, &req); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if len(req.Texts) == 0 {
		fail(c, consts.StatusBadRequest, "texts 不能为空")
		return
	}
	target := strings.TrimSpace(req.TargetLang)
	if target == "" {
		target = "zh-CN"
	}
	translator, _, err := s.pickTranslator(req.ProviderID)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	source := req.SourceLang
	if source == "" {
		source = "auto"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	results := make([]string, 0, len(req.Texts))
	for _, text := range req.Texts {
		if strings.TrimSpace(text) == "" {
			results = append(results, "")
			continue
		}
		value, err := translator.Translate(ctx, text, source, target)
		if err != nil {
			fail(c, consts.StatusBadGateway, err.Error())
			return
		}
		results = append(results, value)
	}
	ok(c, utils.H{"translations": results, "target_lang": target})
}

// ---------- 字幕 ----------

func (s *Server) listSubtitles(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	if !s.movieAccessible(currentUser(c), &movie) {
		fail(c, consts.StatusForbidden, "无权访问该影片")
		return
	}
	var subtitles []model.Subtitle
	s.db.Where("movie_id = ?", id).Order("id DESC").Find(&subtitles)
	if subtitles == nil {
		subtitles = []model.Subtitle{}
	}
	ok(c, utils.H{"items": subtitles})
}

type subtitleCandidateDTO struct {
	SourceID   uint   `json:"source_id"`
	Source     string `json:"source"`
	SourceType string `json:"source_type"`
	Title      string `json:"title"`
	Language   string `json:"language"`
	Format     string `json:"format"`
	URL        string `json:"url"`
	Score      int    `json:"score"`
	Direct     bool   `json:"direct"`
}

func (s *Server) searchSubtitles(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	if !s.movieAccessible(currentUser(c), &movie) {
		fail(c, consts.StatusForbidden, "无权访问该影片")
		return
	}
	var req struct {
		Query    string `json:"query"`
		Language string `json:"language"`
	}
	_ = bindJSON(c, &req)
	query := strings.TrimSpace(req.Query)
	if query == "" {
		query = strings.TrimSpace(movie.Code)
	}
	if query == "" {
		query = movie.OriginalTitle
	}
	if query == "" {
		query = movie.Title
	}
	if query == "" {
		fail(c, consts.StatusBadRequest, "缺少搜索关键词")
		return
	}
	var sources []model.SubtitleSource
	s.db.Where("enabled = ?", true).Order("id ASC").Find(&sources)
	if len(sources) == 0 {
		ok(c, utils.H{"items": []subtitleCandidateDTO{}, "errors": []map[string]string{}, "query": query})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	var mu sync.Mutex
	items := make([]subtitleCandidateDTO, 0)
	errorsList := make([]map[string]string, 0)
	for _, source := range sources {
		wg.Add(1)
		go func(src model.SubtitleSource) {
			defer wg.Done()
			provider, err := providers.BuildSubtitleProvider(src)
			if err != nil {
				mu.Lock()
				errorsList = append(errorsList, map[string]string{"source": src.Name, "error": err.Error()})
				mu.Unlock()
				return
			}
			candidates, err := provider.Search(ctx, query, req.Language)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errorsList = append(errorsList, map[string]string{"source": src.Name, "error": err.Error()})
				return
			}
			for _, candidate := range candidates {
				items = append(items, subtitleCandidateDTO{
					SourceID: src.ID, Source: src.Name, SourceType: src.Type,
					Title: candidate.Title, Language: candidate.Language, Format: candidate.Format,
					URL: candidate.URL, Score: candidate.Score, Direct: candidate.Direct,
				})
			}
		}(source)
	}
	wg.Wait()
	ok(c, utils.H{"items": items, "errors": errorsList, "query": query})
}

func (s *Server) downloadSubtitle(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var req struct {
		SourceID uint   `json:"source_id"`
		Title    string `json:"title"`
		Language string `json:"language"`
		Format   string `json:"format"`
		URL      string `json:"url"`
		Direct   bool   `json:"direct"`
	}
	if err := bindJSON(c, &req); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if req.SourceID == 0 || req.URL == "" {
		fail(c, consts.StatusBadRequest, "缺少字幕源或下载地址")
		return
	}
	var source model.SubtitleSource
	if err := s.db.First(&source, req.SourceID).Error; err != nil {
		fail(c, consts.StatusBadRequest, "字幕源不存在")
		return
	}
	provider, err := providers.BuildSubtitleProvider(source)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	content, format, err := provider.Fetch(ctx, providers.SubtitleCandidate{
		Title: req.Title, Language: req.Language, Format: req.Format, URL: req.URL, Direct: req.Direct,
	})
	if err != nil {
		fail(c, consts.StatusBadGateway, err.Error())
		return
	}
	if len(content) == 0 {
		fail(c, consts.StatusBadGateway, "字幕内容为空")
		return
	}
	format = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(format), "."))
	if format == "" {
		format = "srt"
	}
	dir := filepath.Join(s.cfg.DataDir, "subtitles", strconv.FormatUint(uint64(movie.ID), 10))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(c, consts.StatusInternalServerError, "创建字幕目录失败: "+err.Error())
		return
	}
	filePath := filepath.Join(dir, uuid.NewString()+"."+format)
	if err := os.WriteFile(filePath, content, 0o644); err != nil {
		fail(c, consts.StatusInternalServerError, "保存字幕失败: "+err.Error())
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = movie.Title + " 字幕"
	}
	language := strings.TrimSpace(req.Language)
	if language == "" {
		language = "zh"
	}
	subtitle := model.Subtitle{
		MovieID: movie.ID, Title: title, Language: language, Format: format,
		Source: source.Name, FilePath: filePath,
	}
	if err := s.db.Create(&subtitle).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存字幕记录失败: "+err.Error())
		return
	}
	ok(c, subtitle)
}

func (s *Server) deleteSubtitle(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var subtitle model.Subtitle
	if err := s.db.First(&subtitle, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "字幕不存在")
		return
	}
	if subtitle.FilePath != "" {
		_ = os.Remove(subtitle.FilePath)
	}
	s.db.Delete(&subtitle)
	ok(c, utils.H{"deleted": true})
}

func (s *Server) subtitleFile(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var subtitle model.Subtitle
	if err := s.db.First(&subtitle, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "字幕不存在")
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, subtitle.MovieID).Error; err == nil {
		if !s.movieAccessible(currentUser(c), &movie) {
			fail(c, consts.StatusForbidden, "无权访问该字幕")
			return
		}
	}
	raw, err := os.ReadFile(subtitle.FilePath)
	if err != nil {
		fail(c, consts.StatusNotFound, "字幕文件不存在或已被移动")
		return
	}
	if strings.EqualFold(c.Query("format"), "vtt") {
		vtt := providers.SRTToVTT(string(raw))
		c.Data(consts.StatusOK, "text/vtt; charset=utf-8", []byte(vtt))
		return
	}
	c.Data(consts.StatusOK, "text/plain; charset=utf-8", raw)
}

// ---------- 播放 ----------

func videoContentType(filePath string) string {
	switch strings.ToLower(filepath.Ext(filePath)) {
	case ".mp4", ".m4v":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".mkv":
		return "video/x-matroska"
	case ".mov":
		return "video/quicktime"
	case ".avi":
		return "video/x-msvideo"
	case ".ts", ".m2ts":
		return "video/mp2t"
	case ".flv":
		return "video/x-flv"
	case ".wmv":
		return "video/x-ms-wmv"
	default:
		return "application/octet-stream"
	}
}

type streamingCloser struct {
	reader  io.ReadCloser
	cmd     *exec.Cmd
	cleanup func()
}

// limitedReadCloser 在限制读取长度的同时保留对底层 reader 的关闭能力。
type limitedReadCloser struct {
	io.Reader
	io.Closer
}

func (s *streamingCloser) Read(p []byte) (int, error) {
	n, err := s.reader.Read(p)
	if err != nil {
		_ = s.reader.Close()
		if s.cmd != nil && s.cmd.Process != nil {
			_ = s.cmd.Process.Kill()
			_ = s.cmd.Wait()
		}
		if s.cleanup != nil {
			s.cleanup()
			s.cleanup = nil
		}
	}
	return n, err
}

func parseByteRange(header string, size int64) (start, end int64, valid bool) {
	if !strings.HasPrefix(header, "bytes=") {
		return 0, 0, false
	}
	spec := strings.TrimPrefix(header, "bytes=")
	if idx := strings.Index(spec, ","); idx >= 0 {
		spec = spec[:idx]
	}
	parts := strings.SplitN(spec, "-", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	if parts[0] == "" {
		// bytes=-suffix
		suffix, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || suffix <= 0 {
			return 0, 0, false
		}
		if suffix > size {
			suffix = size
		}
		return size - suffix, size - 1, true
	}
	startValue, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || startValue < 0 || startValue >= size {
		return 0, 0, false
	}
	if parts[1] == "" {
		return startValue, size - 1, true
	}
	endValue, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || endValue < startValue {
		return 0, 0, false
	}
	if endValue >= size {
		endValue = size - 1
	}
	return startValue, endValue, true
}

func (s *Server) streamMovie(c *app.RequestContext) {
	user := currentUser(c)
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return
	}
	if !s.movieAccessible(user, &movie) {
		fail(c, consts.StatusForbidden, "无权播放该影片")
		return
	}
	if strings.TrimSpace(movie.FilePath) == "" {
		fail(c, consts.StatusNotFound, "该影片尚未关联媒体文件，可在编辑影片中填写文件路径")
		return
	}
	var library model.Library
	if err := s.db.First(&library, movie.LibraryID).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片所属媒体库不存在")
		return
	}
	var storage model.Storage
	if err := s.db.First(&storage, library.StorageID).Error; err != nil {
		fail(c, consts.StatusNotFound, "媒体库绑定的存储不存在")
		return
	}
	adapter, err := providers.BuildStorageAdapter(storage)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	transcodeMode := strings.EqualFold(c.Query("mode"), "transcode")
	if transcodeMode && movie.Duration <= 0 {
		if duration, probed := s.probeMovieDuration(context.Background(), adapter, movie.FilePath); probed {
			movie.Duration = duration
			_ = s.db.Model(&model.Movie{}).Where("id = ? AND duration <= 0", movie.ID).Update("duration", duration).Error
		}
	}
	if target, ok := s.probeTarget(context.Background(), adapter, movie.FilePath); ok && isRemoteMediaURL(target) {
		s.persistPlaybackResolution(context.Background(), movie.ID, target)
	}
	if isStrmFile(movie.FilePath) {
		s.streamStrmMovie(c, movie, adapter, transcodeMode)
		return
	}
	reader, size, err := adapter.Open(context.Background(), movie.FilePath)
	if err != nil {
		fail(c, consts.StatusNotFound, "无法读取媒体文件: "+err.Error())
		return
	}
	localPath := ""
	if transcodeMode {
		if local, okLocal := adapter.(providers.LocalPathProvider); okLocal {
			if fullPath, okPath := local.LocalPath(movie.FilePath); okPath {
				localPath = fullPath
			}
		}
	}
	s.serveMediaReader(c, movie.ID, movie.FilePath, reader, size, localPath)
}

// serveMediaReader 输出媒体流：转码模式交给 ffmpeg，原画模式支持 HTTP Range。
func (s *Server) serveMediaReader(c *app.RequestContext, movieID uint, mediaPath string, reader io.ReadCloser, size int64, localPath string) {
	if strings.EqualFold(c.Query("mode"), "transcode") {
		if localPath != "" {
			_ = reader.Close()
			s.streamTranscoded(c, localPath, mediaPath, nil, movieID)
			return
		}
		s.streamTranscoded(c, "", mediaPath, reader, movieID)
		return
	}
	contentType := videoContentType(mediaPath)
	c.Header("Accept-Ranges", "bytes")
	c.Header("Content-Type", contentType)
	c.Header("Cache-Control", "no-store")
	rangeHeader := string(c.GetHeader("Range"))
	if rangeHeader == "" {
		c.Header("Content-Length", strconv.FormatInt(size, 10))
		c.Status(consts.StatusOK)
		c.Response.SetBodyStream(&streamingCloser{reader: reader}, int(size))
		return
	}
	start, end, valid := parseByteRange(rangeHeader, size)
	if !valid {
		_ = reader.Close()
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", size))
		fail(c, consts.StatusRequestedRangeNotSatisfiable, "请求的范围无效")
		return
	}
	length := end - start + 1
	if start > 0 {
		if _, err := io.CopyN(io.Discard, reader, start); err != nil {
			_ = reader.Close()
			fail(c, consts.StatusInternalServerError, "读取媒体文件失败")
			return
		}
	}
	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
	c.Header("Content-Length", strconv.FormatInt(length, 10))
	c.Status(consts.StatusPartialContent)
	c.Response.SetBodyStream(&streamingCloser{reader: &limitedReadCloser{Reader: io.LimitReader(reader, length), Closer: reader}}, int(length))
}

// streamTranscoded 使用 ffmpeg 转码为可流式播放的碎片化 MP4。
// inputPath 非空时直接读取本地文件；否则先把远端/内存流落盘到临时文件再转码，
// 以兼容 moov 位于文件末尾、无法通过管道读取的 MP4 容器。
func (s *Server) streamTranscoded(c *app.RequestContext, inputPath, displayPath string, source io.ReadCloser, movieID uint) {
	stagedInput := inputPath == ""
	ffmpegPath, err := exec.LookPath(s.cfg.FFmpegPath)
	if err != nil {
		if source != nil {
			_ = source.Close()
		}
		fail(c, consts.StatusNotImplemented, "未检测到 ffmpeg，无法转码播放，请改用原视频播放")
		return
	}
	var cleanup func()
	if inputPath == "" {
		if source == nil {
			fail(c, consts.StatusBadRequest, "缺少媒体输入")
			return
		}
		tmpDir := filepath.Join(s.cfg.DataDir, "tmp")
		if err := os.MkdirAll(tmpDir, 0o755); err != nil {
			_ = source.Close()
			fail(c, consts.StatusInternalServerError, "创建临时目录失败: "+err.Error())
			return
		}
		tmp, err := os.CreateTemp(tmpDir, "transcode-*"+filepath.Ext(displayPath))
		if err != nil {
			_ = source.Close()
			fail(c, consts.StatusInternalServerError, "创建临时文件失败: "+err.Error())
			return
		}
		inputPath = tmp.Name()
		if _, err := io.Copy(tmp, source); err != nil {
			_ = tmp.Close()
			_ = source.Close()
			_ = os.Remove(inputPath)
			fail(c, consts.StatusInternalServerError, "读取媒体文件失败: "+err.Error())
			return
		}
		_ = tmp.Close()
		_ = source.Close()
		cleanup = func() { _ = os.Remove(inputPath) }
	}
	if movieID > 0 {
		var movie model.Movie
		if err := s.db.Select("duration", "resolution").First(&movie, movieID).Error; err == nil {
			if movie.Duration <= 0 {
				if duration, ok := s.probeMediaDuration(context.Background(), inputPath); ok {
					_ = s.db.Model(&model.Movie{}).Where("id = ? AND duration <= 0", movieID).Update("duration", duration).Error
				}
			}
			if stagedInput && strings.TrimSpace(movie.Resolution) == "" {
				s.persistPlaybackResolution(context.Background(), movieID, inputPath)
			}
		}
	}
	args := []string{"-hide_banner", "-loglevel", "error"}
	if strings.HasPrefix(inputPath, "http://") || strings.HasPrefix(inputPath, "https://") {
		args = append(args,
			"-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0",
			"-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "5",
		)
	}
	if startAt, parseErr := strconv.ParseFloat(c.Query("start"), 64); parseErr == nil && startAt > 0 && startAt < 315360000 {
		args = append(args, "-ss", strconv.FormatFloat(startAt, 'f', 3, 64))
	}
	args = append(args, "-i", inputPath)
	if audioIndex, parseErr := strconv.Atoi(c.Query("audio")); parseErr == nil && audioIndex >= 0 {
		args = append(args, "-map", "0:v:0?", "-map", "0:"+strconv.Itoa(audioIndex), "-sn")
	}
	args = append(args,
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "23",
		"-c:a", "aac", "-b:a", "128k",
		"-movflags", "frag_keyframe+empty_moov+default_base_moof",
		"-f", "mp4", "pipe:1",
	)
	cmd := exec.Command(ffmpegPath, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		if cleanup != nil {
			cleanup()
		}
		fail(c, consts.StatusInternalServerError, "启动转码进程失败: "+err.Error())
		return
	}
	if err := cmd.Start(); err != nil {
		if cleanup != nil {
			cleanup()
		}
		fail(c, consts.StatusInternalServerError, "启动转码进程失败: "+err.Error())
		return
	}
	c.Header("Content-Type", "video/mp4")
	c.Header("Cache-Control", "no-store")
	c.Status(consts.StatusOK)
	c.Response.SetBodyStream(&streamingCloser{reader: stdout, cmd: cmd, cleanup: cleanup}, -1)
}
