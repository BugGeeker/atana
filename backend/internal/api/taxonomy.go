package api

import (
	"context"
	"strings"
	"time"

	"atana/internal/model"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

type actorListItem struct {
	ID           uint     `json:"id"`
	Avatar       string   `json:"avatar"`
	NameCN       string   `json:"name_cn"`
	NameOriginal string   `json:"name_original"`
	Overview     string   `json:"overview"`
	MovieCount   int64    `json:"movie_count"`
	Characters   []string `json:"characters"`
	Favorite     bool     `json:"favorite"`
}

func (s *Server) listActors(c *app.RequestContext) {
	query := s.db.Model(&model.Actor{})
	if keyword := strings.TrimSpace(c.Query("query")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name_cn LIKE ? OR name_original LIKE ?", like, like)
	}
	if strings.EqualFold(strings.TrimSpace(c.Query("favorite")), "yes") {
		query = query.Where("favorite = ?", true)
	}
	var actors []model.Actor
	query.Order("id ASC").Find(&actors)

	type countRow struct {
		ActorID    uint
		MovieCount int64
	}
	var counts []countRow
	s.db.Model(&model.MovieActor{}).Select("actor_id, COUNT(DISTINCT movie_id) AS movie_count").Group("actor_id").Scan(&counts)
	countMap := map[uint]int64{}
	for _, row := range counts {
		countMap[row.ActorID] = row.MovieCount
	}
	type charRow struct {
		ActorID   uint
		Character string
	}
	var chars []charRow
	s.db.Model(&model.MovieActor{}).Select("DISTINCT actor_id, character").Where("character <> ''").Scan(&chars)
	charMap := map[uint][]string{}
	for _, row := range chars {
		charMap[row.ActorID] = append(charMap[row.ActorID], row.Character)
	}
	items := make([]actorListItem, 0, len(actors))
	for _, actor := range actors {
		characters := charMap[actor.ID]
		if characters == nil {
			characters = []string{}
		}
		items = append(items, actorListItem{
			ID: actor.ID, Avatar: actor.Avatar, NameCN: actor.NameCN, NameOriginal: actor.NameOriginal,
			Overview: actor.Overview, MovieCount: countMap[actor.ID], Characters: characters, Favorite: actor.Favorite,
		})
	}
	ok(c, utils.H{"items": items, "total": len(items)})
}

type actorInput struct {
	Avatar       string `json:"avatar"`
	NameCN       string `json:"name_cn"`
	NameOriginal string `json:"name_original"`
	Overview     string `json:"overview"`
}

type actorCredit struct {
	MediaType   string `json:"media_type"`
	MediaID     uint   `json:"media_id"`
	Title       string `json:"title"`
	Cover       string `json:"cover"`
	ReleaseDate string `json:"release_date"`
	Job         string `json:"job"`
	Character   string `json:"character"`
}

func (s *Server) getActor(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var actor model.Actor
	if err := s.db.First(&actor, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "演员不存在")
		return
	}
	user := currentUser(c)
	credits := make([]actorCredit, 0)
	var movieLinks []model.MovieActor
	if err := s.db.Where("actor_id = ?", id).Order("id ASC").Find(&movieLinks).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "读取演职关联失败")
		return
	}
	for _, link := range movieLinks {
		var movie model.Movie
		if s.db.First(&movie, link.MovieID).Error != nil || !s.movieAccessible(user, &movie) {
			continue
		}
		if movie.SeriesID != 0 {
			continue
		}
		credits = append(credits, actorCredit{MediaType: "movie", MediaID: movie.ID, Title: movie.Title, Cover: movie.Cover, ReleaseDate: movie.ReleaseDate, Job: link.Job, Character: link.Character})
	}
	var seriesLinks []model.SeriesActor
	if err := s.db.Where("actor_id = ?", id).Order("id ASC").Find(&seriesLinks).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "读取剧集演职关联失败")
		return
	}
	for _, link := range seriesLinks {
		var series model.Series
		if s.db.First(&series, link.SeriesID).Error != nil || !s.canAccessLibrary(user, series.LibraryID) {
			continue
		}
		credits = append(credits, actorCredit{MediaType: "series", MediaID: series.ID, Title: series.Title, Cover: series.Cover, ReleaseDate: series.FirstAirDate, Job: link.Job, Character: link.Character})
	}
	ok(c, utils.H{"actor": actor, "credits": credits})
}

func (s *Server) createActor(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var input actorInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	input.NameCN = strings.TrimSpace(input.NameCN)
	input.NameOriginal = strings.TrimSpace(input.NameOriginal)
	if input.NameCN == "" && input.NameOriginal == "" {
		fail(c, consts.StatusBadRequest, "中文名与原名至少填写一项")
		return
	}
	if input.NameCN == "" {
		input.NameCN = input.NameOriginal
	}
	if input.NameOriginal == "" {
		input.NameOriginal = input.NameCN
	}
	actor := model.Actor{Avatar: strings.TrimSpace(input.Avatar), NameCN: input.NameCN, NameOriginal: input.NameOriginal, Overview: strings.TrimSpace(input.Overview)}
	if err := s.db.Create(&actor).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建演员失败: "+err.Error())
		return
	}
	ok(c, actor)
}

func (s *Server) updateActor(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var actor model.Actor
	if err := s.db.First(&actor, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "演员不存在")
		return
	}
	var input actorInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	actor.Avatar = strings.TrimSpace(input.Avatar)
	actor.NameCN = strings.TrimSpace(input.NameCN)
	actor.NameOriginal = strings.TrimSpace(input.NameOriginal)
	actor.Overview = strings.TrimSpace(input.Overview)
	if actor.NameCN == "" && actor.NameOriginal == "" {
		fail(c, consts.StatusBadRequest, "中文名与原名至少填写一项")
		return
	}
	if actor.NameCN == "" {
		actor.NameCN = actor.NameOriginal
	}
	if err := s.db.Save(&actor).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存演员失败: "+err.Error())
		return
	}
	ok(c, actor)
}

func (s *Server) deleteActor(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var actor model.Actor
	if err := s.db.First(&actor, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "演员不存在")
		return
	}
	s.db.Where("actor_id = ?", id).Delete(&model.MovieActor{})
	s.db.Delete(&actor)
	ok(c, utils.H{"deleted": true})
}

func (s *Server) setActorFavorite(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var actor model.Actor
	if err := s.db.First(&actor, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "演员不存在")
		return
	}
	var input struct {
		Favorite *bool `json:"favorite"`
	}
	if err := bindJSON(c, &input); err != nil || input.Favorite == nil {
		fail(c, consts.StatusBadRequest, "收藏状态无效")
		return
	}
	actor.Favorite = *input.Favorite
	if *input.Favorite {
		now := time.Now()
		actor.FavoritedAt = &now
	} else {
		actor.FavoritedAt = nil
	}
	if err := s.db.Save(&actor).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "更新演员收藏失败")
		return
	}
	ok(c, actor)
}

// ---------- 分类 ----------

func (s *Server) listCategories(c *app.RequestContext) {
	var categories []model.Category
	s.db.Order("id ASC").Find(&categories)
	type countRow struct {
		CategoryID uint
		MovieCount int64
	}
	var counts []countRow
	s.db.Model(&model.MovieCategory{}).Select("category_id, COUNT(*) AS movie_count").Group("category_id").Scan(&counts)
	countMap := map[uint]int64{}
	for _, row := range counts {
		countMap[row.CategoryID] = row.MovieCount
	}
	items := make([]categoryDTO, 0, len(categories))
	for _, category := range categories {
		items = append(items, categoryDTO{
			ID: category.ID, RawName: category.RawName, DisplayName: category.DisplayName,
			Visible: category.Visible, MovieCount: countMap[category.ID],
		})
	}
	ok(c, utils.H{"items": items, "total": len(items)})
}

type categoryInput struct {
	RawName     string `json:"raw_name"`
	DisplayName string `json:"display_name"`
	Visible     *bool  `json:"visible"`
}

func (s *Server) createCategory(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var input categoryInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	rawName := strings.TrimSpace(input.RawName)
	if rawName == "" {
		fail(c, consts.StatusBadRequest, "原始分类名不能为空")
		return
	}
	var exists int64
	s.db.Model(&model.Category{}).Where("raw_name = ?", rawName).Count(&exists)
	if exists > 0 {
		fail(c, consts.StatusConflict, "该原始分类名已存在")
		return
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = rawName
	}
	visible := true
	if input.Visible != nil {
		visible = *input.Visible
	}
	category := model.Category{RawName: rawName, DisplayName: displayName, Visible: visible}
	if err := s.db.Create(&category).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "创建分类失败: "+err.Error())
		return
	}
	ok(c, categoryDTO{ID: category.ID, RawName: category.RawName, DisplayName: category.DisplayName, Visible: category.Visible})
}

func (s *Server) updateCategory(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var category model.Category
	if err := s.db.First(&category, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "分类不存在")
		return
	}
	var input categoryInput
	if err := bindJSON(c, &input); err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	if rawName := strings.TrimSpace(input.RawName); rawName != "" {
		category.RawName = rawName
	}
	category.DisplayName = strings.TrimSpace(input.DisplayName)
	if category.DisplayName == "" {
		category.DisplayName = category.RawName
	}
	if input.Visible != nil {
		category.Visible = *input.Visible
	}
	if err := s.db.Save(&category).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "保存分类失败: "+err.Error())
		return
	}
	ok(c, categoryDTO{ID: category.ID, RawName: category.RawName, DisplayName: category.DisplayName, Visible: category.Visible})
}

func (s *Server) deleteCategory(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var category model.Category
	if err := s.db.First(&category, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "分类不存在")
		return
	}
	s.db.Where("category_id = ?", id).Delete(&model.MovieCategory{})
	s.db.Delete(&category)
	ok(c, utils.H{"deleted": true})
}

func (s *Server) translateCategories(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var req struct {
		ProviderID uint   `json:"provider_id"`
		TargetLang string `json:"target_lang"`
		Force      bool   `json:"force"`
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
	var categories []model.Category
	s.db.Order("id ASC").Find(&categories)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	updated := 0
	for index, category := range categories {
		if !req.Force && category.DisplayName != "" && category.DisplayName != category.RawName {
			continue
		}
		value, err := translator.Translate(ctx, category.RawName, "auto", target)
		if err != nil {
			fail(c, consts.StatusBadGateway, "翻译分类失败: "+err.Error())
			return
		}
		if value == "" {
			continue
		}
		category.DisplayName = value
		s.db.Model(&model.Category{}).Where("id = ?", category.ID).Update("display_name", value)
		categories[index] = category
		updated++
	}
	var counts []struct {
		CategoryID uint
		MovieCount int64
	}
	s.db.Model(&model.MovieCategory{}).Select("category_id, COUNT(*) AS movie_count").Group("category_id").Scan(&counts)
	countMap := map[uint]int64{}
	for _, row := range counts {
		countMap[row.CategoryID] = row.MovieCount
	}
	items := make([]categoryDTO, 0, len(categories))
	for _, category := range categories {
		items = append(items, categoryDTO{
			ID: category.ID, RawName: category.RawName, DisplayName: category.DisplayName,
			Visible: category.Visible, MovieCount: countMap[category.ID],
		})
	}
	ok(c, utils.H{"items": items, "updated": updated, "provider": provider.Name})
}
