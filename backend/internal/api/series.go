package api

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"atana/internal/model"
	"atana/internal/providers"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

type seriesDTO struct {
	model.Series
	LibraryName  string        `json:"library_name"`
	EpisodeCount int64         `json:"episode_count"`
	SeasonCount  int64         `json:"season_count"`
	Scraped      bool          `json:"scraped"`
	Actors       []actorDTO    `json:"actors"`
	Categories   []categoryDTO `json:"categories"`
}

// seriesSeasonDTO 按季聚合单集，供剧集详情页展示季列表与集列表。
type seriesSeasonDTO struct {
	SeasonNumber int        `json:"season_number"`
	Title        string     `json:"title"`
	Overview     string     `json:"overview"`
	Poster       string     `json:"poster"`
	AirDate      string     `json:"air_date"`
	EpisodeCount int        `json:"episode_count"`
	Episodes     []movieDTO `json:"episodes"`
}

type seriesDetailDTO struct {
	Series  seriesDTO         `json:"series"`
	Seasons []seriesSeasonDTO `json:"seasons"`
}

func (s *Server) buildSeriesDTO(series model.Series, withRelations bool) seriesDTO {
	dto := seriesDTO{
		Series:     series,
		Scraped:    strings.TrimSpace(series.ScrapeSourceID) != "",
		Actors:     []actorDTO{},
		Categories: []categoryDTO{},
	}
	var library model.Library
	if err := s.db.Select("name").First(&library, series.LibraryID).Error; err == nil {
		dto.LibraryName = library.Name
	}
	s.db.Model(&model.Movie{}).Where("series_id = ?", series.ID).Count(&dto.EpisodeCount)
	s.db.Model(&model.Season{}).Where("series_id = ?", series.ID).Count(&dto.SeasonCount)
	if !withRelations {
		return dto
	}
	var links []model.SeriesActor
	s.db.Where("series_id = ?", series.ID).Order("`order` ASC, id ASC").Find(&links)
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
				ActorID: link.ActorID, NameCN: actor.NameCN, NameOriginal: actor.NameOriginal,
				Avatar: actor.Avatar, Character: link.Character, Job: link.Job,
			})
		}
		sort.SliceStable(dto.Actors, func(i, j int) bool {
			return actorJobRank(dto.Actors[i].Job) < actorJobRank(dto.Actors[j].Job)
		})
	}
	var categories []model.Category
	s.db.Raw("SELECT c.* FROM categories c INNER JOIN series_categories sc ON sc.category_id = c.id WHERE sc.series_id = ? ORDER BY c.id ASC", series.ID).Scan(&categories)
	for _, category := range categories {
		dto.Categories = append(dto.Categories, categoryDTO{
			ID: category.ID, RawName: category.RawName, DisplayName: category.DisplayName, Visible: category.Visible,
		})
	}
	return dto
}

// listSeries 返回当前用户可访问的剧集列表，并附带单集数量与季数量。
func (s *Server) listSeries(c *app.RequestContext) {
	user := currentUser(c)
	ids, all := s.accessibleLibraryIDs(user)
	if !all && len(ids) == 0 {
		ok(c, utils.H{"items": []seriesDTO{}, "total": 0, "page": 1, "page_size": 24})
		return
	}
	query := s.db.Model(&model.Series{})
	if !all {
		query = query.Where("library_id IN ?", ids)
	}
	if libraryID := queryUint(c, "library_id"); libraryID > 0 {
		if !s.canAccessLibrary(user, libraryID) {
			fail(c, consts.StatusForbidden, "无权访问该媒体库")
			return
		}
		query = query.Where("library_id = ?", libraryID)
	}
	if keyword := strings.TrimSpace(c.Query("query")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR original_title LIKE ?", like, like)
	}
	if categoryID := queryUint(c, "category_id"); categoryID > 0 {
		seriesIDs := s.db.Model(&model.SeriesCategory{}).Select("series_id").Where("category_id = ?", categoryID)
		query = query.Where("id IN (?)", seriesIDs)
	}
	if country := strings.TrimSpace(c.Query("country")); country != "" {
		query = query.Where("country = ?", country)
	}
	if year := strings.TrimSpace(c.Query("year")); year != "" {
		query = query.Where("first_air_date LIKE ?", year+"%")
	}
	for _, filter := range []struct{ key, column string }{
		{key: "resolution", column: "resolution"},
		{key: "video_range", column: "video_range"},
		{key: "audio_spec", column: "audio_spec"},
	} {
		if value := strings.TrimSpace(c.Query(filter.key)); value != "" {
			episodeSeriesIDs := s.db.Model(&model.Movie{}).Select("series_id").Where("series_id <> 0 AND "+filter.column+" = ?", value)
			query = query.Where("id IN (?)", episodeSeriesIDs)
		}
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
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "查询剧集失败")
		return
	}
	page := queryInt(c, "page", 1)
	if page < 1 {
		page = 1
	}
	pageSize := queryInt(c, "page_size", 24)
	if pageSize < 1 || pageSize > 100 {
		pageSize = 24
	}
	sortField := "created_at"
	switch strings.ToLower(strings.TrimSpace(c.Query("sort"))) {
	case "date", "release_date":
		sortField = "first_air_date"
	case "score", "rating":
		sortField = "rating"
	case "title":
		sortField = "title"
	case "updated":
		sortField = "updated_at"
	case "added", "":
		sortField = "created_at"
	}
	order := "DESC"
	if strings.EqualFold(c.Query("order"), "asc") {
		order = "ASC"
	}
	var seriesList []model.Series
	query.Order(sortField + " " + order + ", id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&seriesList)
	items := make([]seriesDTO, 0, len(seriesList))
	type countRow struct {
		SeriesID     uint
		EpisodeCount int64
		SeasonCount  int64
	}
	countMap := map[uint]countRow{}
	if len(seriesList) > 0 {
		seriesIDs := make([]uint, 0, len(seriesList))
		for _, series := range seriesList {
			seriesIDs = append(seriesIDs, series.ID)
		}
		var rows []countRow
		s.db.Model(&model.Movie{}).
			Select("series_id, COUNT(*) AS episode_count, COUNT(DISTINCT season_number) AS season_count").
			Where("series_id IN ?", seriesIDs).
			Group("series_id").
			Scan(&rows)
		for _, row := range rows {
			countMap[row.SeriesID] = row
		}
	}
	for i := range seriesList {
		item := s.buildSeriesDTO(seriesList[i], false)
		if row, ok := countMap[seriesList[i].ID]; ok {
			item.EpisodeCount = row.EpisodeCount
			item.SeasonCount = row.SeasonCount
		}
		items = append(items, item)
	}
	ok(c, utils.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (s *Server) setSeriesFlag(c *app.RequestContext, field string) {
	user := currentUser(c)
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var series model.Series
	if err := s.db.First(&series, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "剧集不存在")
		return
	}
	if !s.canAccessLibrary(user, series.LibraryID) {
		fail(c, consts.StatusForbidden, "无权修改该剧集")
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
		series.Watched = *value
	} else {
		series.Favorite = *value
		if *value {
			now := time.Now()
			series.FavoritedAt = &now
			updates["favorited_at"] = &now
		} else {
			series.FavoritedAt = nil
			updates["favorited_at"] = nil
		}
	}
	if err := s.db.Model(&series).Updates(updates).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存剧集状态失败: "+err.Error())
		return
	}
	ok(c, s.buildSeriesDTO(series, true))
}

func (s *Server) setSeriesWatched(c *app.RequestContext) {
	s.setSeriesFlag(c, "watched")
}

func (s *Server) setSeriesFavorite(c *app.RequestContext) {
	s.setSeriesFlag(c, "favorite")
}

// getSeries 返回剧集详情：剧集元数据、演职人员、分类，以及按季分组的单集列表。
func (s *Server) getSeries(c *app.RequestContext) {
	user := currentUser(c)
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var series model.Series
	if err := s.db.First(&series, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "剧集不存在")
		return
	}
	if !s.canAccessLibrary(user, series.LibraryID) {
		fail(c, consts.StatusForbidden, "无权访问该剧集")
		return
	}
	var episodes []model.Movie
	s.db.Where("series_id = ?", series.ID).Order("season_number ASC, episode_number ASC, id ASC").Find(&episodes)
	var seasonRecords []model.Season
	s.db.Where("series_id = ?", series.ID).Order("season_number ASC").Find(&seasonRecords)
	seasonMeta := map[int]model.Season{}
	for _, record := range seasonRecords {
		seasonMeta[record.SeasonNumber] = record
	}
	grouped := map[int][]movieDTO{}
	for _, episode := range episodes {
		grouped[episode.SeasonNumber] = append(grouped[episode.SeasonNumber], s.buildMovieDTO(episode, false))
	}
	numbers := make([]int, 0, len(grouped))
	for number := range grouped {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)
	seasons := make([]seriesSeasonDTO, 0, len(numbers))
	for _, number := range numbers {
		item := seriesSeasonDTO{
			SeasonNumber: number,
			Title:        fmt.Sprintf("第 %d 季", number),
			EpisodeCount: len(grouped[number]),
			Episodes:     grouped[number],
		}
		if meta, exists := seasonMeta[number]; exists {
			if strings.TrimSpace(meta.Title) != "" {
				item.Title = meta.Title
			}
			item.Overview = meta.Overview
			item.Poster = meta.Poster
			item.AirDate = meta.AirDate
		}
		seasons = append(seasons, item)
	}
	ok(c, seriesDetailDTO{Series: s.buildSeriesDTO(series, true), Seasons: seasons})
}

type seriesInput struct {
	Title         string            `json:"title"`
	OriginalTitle string            `json:"original_title"`
	Cover         string            `json:"cover"`
	Backdrop      string            `json:"backdrop"`
	Logo          string            `json:"logo"`
	Overview      string            `json:"overview"`
	Rating        float64           `json:"rating"`
	FirstAirDate  string            `json:"first_air_date"`
	Country       string            `json:"country"`
	Certification string            `json:"certification"`
	CategoryIDs   []uint            `json:"category_ids"`
	CategoryNames []string          `json:"category_names"`
	Actors        []movieActorInput `json:"actors"`
}

// updateSeries 手工编辑剧集元数据，可选择同步更新分类与演职人员关系。
func (s *Server) updateSeries(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var series model.Series
	if err := s.db.First(&series, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "剧集不存在")
		return
	}
	var input seriesInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Title) == "" {
		fail(c, consts.StatusBadRequest, "剧名不能为空")
		return
	}
	series.Title = strings.TrimSpace(input.Title)
	series.OriginalTitle = strings.TrimSpace(input.OriginalTitle)
	series.Cover = strings.TrimSpace(input.Cover)
	series.Backdrop = strings.TrimSpace(input.Backdrop)
	series.Logo = strings.TrimSpace(input.Logo)
	series.Overview = input.Overview
	series.Rating = input.Rating
	series.FirstAirDate = strings.TrimSpace(input.FirstAirDate)
	series.Country = strings.TrimSpace(input.Country)
	series.Certification = strings.TrimSpace(input.Certification)
	if err := s.db.Save(&series).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存剧集失败: "+err.Error())
		return
	}
	if input.CategoryIDs != nil || input.CategoryNames != nil {
		_ = s.replaceSeriesCategories(series.ID, input.CategoryIDs, input.CategoryNames)
	}
	if input.Actors != nil {
		_ = s.replaceSeriesActors(series.ID, input.Actors)
	}
	ok(c, s.buildSeriesDTO(series, true))
}

// scrapeSeries 重新刮削剧集级元数据，并为尚未刮削的单集重新触发刮削任务。
func (s *Server) scrapeSeries(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var series model.Series
	if err := s.db.First(&series, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "剧集不存在")
		return
	}
	var req struct {
		SourceID    uint   `json:"source_id"`
		Query       string `json:"query"`
		CandidateID string `json:"candidate_id"`
	}
	_ = bindJSON(c, &req)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	source, requeued, err := s.scrapeSeriesRecord(ctx, &series, req.SourceID, req.Query, req.CandidateID)
	if err != nil {
		fail(c, consts.StatusBadGateway, err.Error())
		return
	}
	ok(c, utils.H{"series": s.buildSeriesDTO(series, true), "provider": source.Name, "requeued": requeued})
}

// scrapeSeriesRecord 按剧名搜索并刮削剧集与季元数据，同时为缺少单集信息的记录重新排队刮削。
func (s *Server) scrapeSeriesRecord(ctx context.Context, series *model.Series, sourceID uint, queryOverride, candidateID string) (*model.ScrapeSource, int, error) {
	source, err := s.pickScrapeSourceForLibrary(series.LibraryID, sourceID)
	if err != nil {
		return nil, 0, err
	}
	scraper, err := providers.BuildScraper(*source)
	if err != nil {
		return nil, 0, err
	}
	query := providers.ScrapeQuery{Title: strings.TrimSpace(series.Title), MediaType: "tv", SourceURL: series.ScrapeSourceURL}
	if title := strings.TrimSpace(queryOverride); title != "" {
		query.Title = title
	}
	if len(series.FirstAirDate) >= 4 {
		query.Year = series.FirstAirDate[:4]
	}
	picked := strings.TrimSpace(candidateID)
	if picked == "" {
		// 已刮削过的剧集优先按保存的刮削源 ID 刷新，避免同名剧集错配。
		picked = storedCandidateID(series.ScrapeSourceID)
	}
	var result *providers.ScrapeResult
	if picked != "" {
		result, err = scraper.Fetch(ctx, query, picked)
		if err != nil {
			result = nil
			picked = ""
			err = nil
		}
	}
	if result == nil {
		items, searchErr := scraper.Search(ctx, query)
		if searchErr != nil {
			return nil, 0, searchErr
		}
		best := providers.PickBestCandidate(items, query.Title, query.Year)
		if best == nil {
			return nil, 0, fmt.Errorf("未找到与「%s」匹配的剧集", query.Title)
		}
		picked = best.ID
		result, err = scraper.Fetch(ctx, query, picked)
		if err != nil {
			return nil, 0, err
		}
	}
	if err := s.applySeriesScrapeResult(series, source, result); err != nil {
		return nil, 0, err
	}
	s.applySeasonMetadata(ctx, scraper, series, picked)
	requeued := 0
	var pending []model.Movie
	s.db.Where("series_id = ? AND (episode_title = '' OR episode_title IS NULL)", series.ID).Find(&pending)
	for _, episode := range pending {
		if _, err := s.queue.Enqueue(ctx, "movie:scrape", map[string]uint{"movie_id": episode.ID}); err == nil {
			requeued++
		}
	}
	return source, requeued, nil
}

// applySeasonMetadata 用刮削源返回的季信息补充季标题、简介、海报与首播日期。
func (s *Server) applySeasonMetadata(ctx context.Context, scraper providers.Scraper, series *model.Series, candidateID string) {
	seasonScraper, ok := scraper.(providers.SeasonScraper)
	if !ok || strings.TrimSpace(candidateID) == "" {
		return
	}
	var seasons []model.Season
	s.db.Where("series_id = ?", series.ID).Find(&seasons)
	for i := range seasons {
		meta, err := seasonScraper.FetchSeason(ctx, candidateID, seasons[i].SeasonNumber)
		if err != nil || meta == nil {
			continue
		}
		updates := map[string]any{}
		if meta.Title != "" && meta.Title != seasons[i].Title {
			updates["title"] = meta.Title
		}
		if meta.Overview != "" {
			updates["overview"] = meta.Overview
		}
		if meta.Poster != "" {
			updates["poster"] = meta.Poster
		}
		if meta.AirDate != "" {
			updates["air_date"] = meta.AirDate
		}
		if len(updates) > 0 {
			s.db.Model(&model.Season{}).Where("id = ?", seasons[i].ID).Updates(updates)
		}
	}
}

// deleteSeries 删除剧集及其全部单集记录，可选择同时删除视频文件。
func (s *Server) deleteSeries(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var series model.Series
	if err := s.db.First(&series, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "剧集不存在")
		return
	}
	deleteFile := false
	switch strings.ToLower(strings.TrimSpace(c.Query("delete_file"))) {
	case "true", "1", "yes":
		deleteFile = true
	}
	var episodes []model.Movie
	s.db.Where("series_id = ?", series.ID).Find(&episodes)
	deletedFiles := 0
	for i := range episodes {
		episode := &episodes[i]
		filePath := strings.TrimSpace(episode.FilePath)
		if filePath != "" {
			if deleteFile {
				if err := s.deleteMovieFile(episode); err != nil {
					fail(c, consts.StatusBadGateway, err.Error())
					return
				}
				deletedFiles++
				s.db.Where("path_hash = ?", removedFilePathHash(episode.LibraryID, filePath)).Delete(&model.RemovedFile{})
			} else {
				s.recordRemovedFile(episode.LibraryID, filePath)
			}
		}
		s.deleteMovieRecords(episode)
	}
	s.db.Where("series_id = ?", series.ID).Delete(&model.Season{})
	s.db.Where("series_id = ?", series.ID).Delete(&model.SeriesActor{})
	s.db.Where("series_id = ?", series.ID).Delete(&model.SeriesCategory{})
	s.db.Delete(&series)
	ok(c, utils.H{"deleted": true, "episodes": len(episodes), "files_deleted": deletedFiles})
}

// storedCandidateID 从保存的刮削源 ID 中解析出刮削源的候选 ID。
// 例如 tmdb:tv:123 → 123，tvdb:456 → 456。
func storedCandidateID(sourceID string) string {
	value := strings.TrimSpace(sourceID)
	if value == "" {
		return ""
	}
	parts := strings.Split(value, ":")
	last := strings.TrimSpace(parts[len(parts)-1])
	if last == "" || last == value {
		return ""
	}
	return last
}

// applyEpisodeScrapeResult 将单集刮削结果写入单集记录，并同步剧集、季元数据。
func (s *Server) applyEpisodeScrapeResult(movie *model.Movie, source *model.ScrapeSource, result *providers.ScrapeResult) error {
	series, err := s.findOrCreateSeries(movie, source, result)
	if err != nil {
		return err
	}
	movie.SeriesID = series.ID
	movie.MediaType = "tv"
	if result.SeasonNumber > 0 {
		movie.SeasonNumber = result.SeasonNumber
	}
	if result.EpisodeNumber > 0 {
		movie.EpisodeNumber = result.EpisodeNumber
	}
	if title := strings.TrimSpace(series.Title); title != "" {
		movie.Title = title
	}
	movie.EpisodeTitle = strings.TrimSpace(result.EpisodeTitle)
	movie.Cover = strings.TrimSpace(result.EpisodeStill)
	if movie.Cover == "" {
		movie.Cover = series.Cover
	}
	if overview := strings.TrimSpace(result.EpisodeOverview); overview != "" {
		movie.Overview = overview
	} else {
		movie.Overview = series.Overview
	}
	movie.Backdrop = series.Backdrop
	movie.Rating = series.Rating
	if airDate := strings.TrimSpace(result.EpisodeAirDate); airDate != "" {
		movie.ReleaseDate = airDate
	} else {
		movie.ReleaseDate = series.FirstAirDate
	}
	movie.Country = series.Country
	movie.Certification = series.Certification
	movie.ScrapeSource = source.Name
	movie.ScrapeSourceID = result.SourceID
	if movie.ScrapeSourceID == "" {
		movie.ScrapeSourceID = fmt.Sprintf("%s:%d", source.Type, movie.ID)
	}
	movie.ScrapeSourceURL = result.SourceURL
	if err := s.db.Save(movie).Error; err != nil {
		return fmt.Errorf("保存单集刮削结果失败: %w", err)
	}
	return nil
}

// applySeriesScrapeResult 将剧集级刮削结果写入剧集记录，并同步分类与演职人员。
func (s *Server) applySeriesScrapeResult(series *model.Series, source *model.ScrapeSource, result *providers.ScrapeResult) error {
	if result == nil {
		return errors.New("刮削结果为空")
	}
	if value := strings.TrimSpace(result.Title); value != "" {
		series.Title = value
	}
	if value := strings.TrimSpace(result.OriginalTitle); value != "" {
		series.OriginalTitle = value
	}
	if value := strings.TrimSpace(result.Cover); value != "" {
		series.Cover = value
	}
	if value := strings.TrimSpace(result.Backdrop); value != "" {
		series.Backdrop = value
	}
	if value := strings.TrimSpace(result.Logo); value != "" {
		series.Logo = value
	}
	if value := strings.TrimSpace(result.Overview); value != "" {
		series.Overview = value
	}
	if result.Rating > 0 {
		series.Rating = result.Rating
	}
	if value := strings.TrimSpace(result.ReleaseDate); value != "" {
		series.FirstAirDate = value
	}
	if value := strings.TrimSpace(result.Country); value != "" {
		series.Country = value
	}
	if value := strings.TrimSpace(result.Certification); value != "" {
		series.Certification = value
	}
	series.ScrapeSource = source.Name
	if value := strings.TrimSpace(result.SourceID); value != "" {
		series.ScrapeSourceID = value
	}
	if value := strings.TrimSpace(result.SourceURL); value != "" {
		series.ScrapeSourceURL = value
	}
	if err := s.db.Save(series).Error; err != nil {
		return fmt.Errorf("保存剧集刮削结果失败: %w", err)
	}
	if len(result.Genres) > 0 {
		if err := s.replaceSeriesCategories(series.ID, nil, result.Genres); err != nil {
			return fmt.Errorf("保存剧集分类失败: %w", err)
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
		if err := s.replaceSeriesActors(series.ID, inputs); err != nil {
			return fmt.Errorf("保存剧集演员失败: %w", err)
		}
	}
	return nil
}

// findOrCreateSeries 按刮削源 ID 或剧名查找已有剧集，不存在时创建，并补齐季记录、分类与演员。
func (s *Server) findOrCreateSeries(movie *model.Movie, source *model.ScrapeSource, result *providers.ScrapeResult) (*model.Series, error) {
	s.seriesMu.Lock()
	defer s.seriesMu.Unlock()

	title := strings.TrimSpace(result.Title)
	sourceID := strings.TrimSpace(result.SourceID)
	var series model.Series
	found := false
	if sourceID != "" {
		if err := s.db.Where("library_id = ? AND scrape_source_id = ?", movie.LibraryID, sourceID).First(&series).Error; err == nil {
			found = true
		}
	}
	if !found && title != "" {
		if err := s.db.Where("library_id = ? AND title = ?", movie.LibraryID, title).First(&series).Error; err == nil {
			found = true
		}
	}
	if !found && movie.SeriesID != 0 {
		if err := s.db.First(&series, movie.SeriesID).Error; err == nil {
			found = true
		}
	}
	if !found {
		series = model.Series{LibraryID: movie.LibraryID}
	}
	if value := title; value != "" {
		series.Title = value
	}
	fillIfEmpty := func(target *string, value string) {
		if strings.TrimSpace(*target) == "" && strings.TrimSpace(value) != "" {
			*target = strings.TrimSpace(value)
		}
	}
	fillIfEmpty(&series.OriginalTitle, result.OriginalTitle)
	fillIfEmpty(&series.Cover, result.Cover)
	fillIfEmpty(&series.Backdrop, result.Backdrop)
	fillIfEmpty(&series.Logo, result.Logo)
	fillIfEmpty(&series.Overview, result.Overview)
	fillIfEmpty(&series.FirstAirDate, result.ReleaseDate)
	fillIfEmpty(&series.Country, result.Country)
	fillIfEmpty(&series.Certification, result.Certification)
	if series.Rating == 0 && result.Rating > 0 {
		series.Rating = result.Rating
	}
	series.ScrapeSource = source.Name
	if sourceID != "" {
		series.ScrapeSourceID = sourceID
	}
	if value := strings.TrimSpace(result.SourceURL); value != "" {
		series.ScrapeSourceURL = value
	}
	if series.ID == 0 {
		if err := s.db.Create(&series).Error; err != nil {
			return nil, fmt.Errorf("创建剧集失败: %w", err)
		}
	} else if err := s.db.Save(&series).Error; err != nil {
		return nil, fmt.Errorf("保存剧集失败: %w", err)
	}
	if err := s.ensureSeason(series.ID, result.SeasonNumber); err != nil {
		return nil, err
	}
	if len(result.Genres) > 0 {
		if err := s.replaceSeriesCategories(series.ID, nil, result.Genres); err != nil {
			return nil, fmt.Errorf("保存剧集分类失败: %w", err)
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
		if err := s.replaceSeriesActors(series.ID, inputs); err != nil {
			return nil, fmt.Errorf("保存剧集演员失败: %w", err)
		}
	}
	return &series, nil
}

// pruneEmptySeries 清理媒体库中已没有单集的剧集记录，供扫描删除单集后调用。
func (s *Server) pruneEmptySeries(libraryID uint) {
	var seriesList []model.Series
	s.db.Where("library_id = ?", libraryID).Find(&seriesList)
	for _, series := range seriesList {
		var count int64
		s.db.Model(&model.Movie{}).Where("series_id = ?", series.ID).Count(&count)
		if count > 0 {
			continue
		}
		s.db.Where("series_id = ?", series.ID).Delete(&model.Season{})
		s.db.Where("series_id = ?", series.ID).Delete(&model.SeriesActor{})
		s.db.Where("series_id = ?", series.ID).Delete(&model.SeriesCategory{})
		s.db.Delete(&series)
	}
}

// ensureSeriesForEpisode 在扫描入库时按剧名创建/复用剧集记录，
// 保证即使刮削失败，单集也能在剧集页面按剧集聚合展示；year 用于辅助刮削匹配。
func (s *Server) ensureSeriesForEpisode(libraryID uint, title, year string, season int) (*model.Series, error) {
	title = strings.TrimSpace(title)
	if libraryID == 0 || title == "" {
		return nil, nil
	}
	s.seriesMu.Lock()
	defer s.seriesMu.Unlock()
	var series model.Series
	if err := s.db.Where("library_id = ? AND title = ?", libraryID, title).First(&series).Error; err != nil {
		series = model.Series{LibraryID: libraryID, Title: title}
		if value := strings.TrimSpace(year); value != "" {
			series.FirstAirDate = value
		}
		if err := s.db.Create(&series).Error; err != nil {
			return nil, err
		}
	} else if strings.TrimSpace(series.FirstAirDate) == "" && strings.TrimSpace(year) != "" {
		series.FirstAirDate = strings.TrimSpace(year)
		s.db.Save(&series)
	}
	if err := s.ensureSeason(series.ID, season); err != nil {
		return &series, err
	}
	return &series, nil
}

// ensureSeason 确保剧集下存在对应季号的季记录，便于详情页展示季列表。
func (s *Server) ensureSeason(seriesID uint, seasonNumber int) error {
	if seriesID == 0 || seasonNumber <= 0 {
		return nil
	}
	var season model.Season
	err := s.db.Where("series_id = ? AND season_number = ?", seriesID, seasonNumber).First(&season).Error
	if err == nil {
		return nil
	}
	season = model.Season{
		SeriesID:     seriesID,
		SeasonNumber: seasonNumber,
		Title:        fmt.Sprintf("第 %d 季", seasonNumber),
	}
	return s.db.Create(&season).Error
}

func (s *Server) replaceSeriesCategories(seriesID uint, categoryIDs []uint, categoryNames []string) error {
	if err := s.db.Where("series_id = ?", seriesID).Delete(&model.SeriesCategory{}).Error; err != nil {
		return err
	}
	seen := map[uint]bool{}
	link := func(categoryID uint) error {
		if seen[categoryID] {
			return nil
		}
		seen[categoryID] = true
		return s.db.Create(&model.SeriesCategory{SeriesID: seriesID, CategoryID: categoryID}).Error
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

func (s *Server) replaceSeriesActors(seriesID uint, inputs []movieActorInput) error {
	if err := s.db.Where("series_id = ?", seriesID).Delete(&model.SeriesActor{}).Error; err != nil {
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
		link := model.SeriesActor{
			SeriesID:  seriesID,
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
