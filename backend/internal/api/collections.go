package api

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"atana/internal/model"
	"atana/internal/providers"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

type collectionDTO struct {
	model.Collection
	MovieCount int64 `json:"movie_count"`
}

// listCollections 返回当前用户可访问影片所属的合集列表，空合集不会展示。
func (s *Server) listCollections(c *app.RequestContext) {
	user := currentUser(c)
	ids, all := s.accessibleLibraryIDs(user)
	if !all && len(ids) == 0 {
		ok(c, utils.H{"items": []collectionDTO{}, "total": 0})
		return
	}

	query := s.db.Model(&model.Collection{})
	if keyword := strings.TrimSpace(c.Query("query")); keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	var collections []model.Collection
	query.Order("name ASC, id ASC").Find(&collections)

	type countRow struct {
		CollectionID uint
		MovieCount   int64
	}
	countQuery := s.db.Model(&model.Movie{}).
		Select("collection_id, COUNT(*) AS movie_count").
		Where("collection_id <> 0")
	if !all {
		countQuery = countQuery.Where("library_id IN ?", ids)
	}
	var counts []countRow
	countQuery.Group("collection_id").Scan(&counts)
	countMap := make(map[uint]int64, len(counts))
	for _, row := range counts {
		countMap[row.CollectionID] = row.MovieCount
	}

	items := make([]collectionDTO, 0, len(collections))
	for _, collection := range collections {
		count := countMap[collection.ID]
		if count == 0 {
			continue
		}
		items = append(items, collectionDTO{Collection: collection, MovieCount: count})
	}
	ok(c, utils.H{"items": items, "total": len(items)})
}

func (s *Server) getCollection(c *app.RequestContext) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var collection model.Collection
	if err := s.db.First(&collection, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "合集不存在")
		return
	}

	user := currentUser(c)
	ids, all := s.accessibleLibraryIDs(user)
	query := s.db.Model(&model.Movie{}).Where("collection_id = ?", id)
	if !all {
		if len(ids) == 0 {
			ok(c, utils.H{
				"collection": collectionDTO{Collection: collection},
				"movies":     []movieDTO{},
			})
			return
		}
		query = query.Where("library_id IN ?", ids)
	}
	var movies []model.Movie
	query.Order("release_date ASC, id ASC").Find(&movies)
	items := make([]movieDTO, 0, len(movies))
	for _, movie := range movies {
		items = append(items, s.buildMovieDTO(movie, false))
	}
	ok(c, utils.H{
		"collection": collectionDTO{Collection: collection, MovieCount: int64(len(items))},
		"movies":     items,
	})
}

// syncCollections 为已刮削但尚未归类合集的 TheMovieDB 影片补全合集信息。
func (s *Server) syncCollections(c *app.RequestContext) {
	if _, allowed := requireAdmin(c); !allowed {
		return
	}
	var source model.ScrapeSource
	if err := s.db.Where("type = ? AND enabled = ?", "tmdb", true).Order("priority ASC, id ASC").First(&source).Error; err != nil {
		fail(c, consts.StatusBadRequest, "没有启用的 TheMovieDB 刮削源，无法同步合集")
		return
	}
	scraper, err := providers.BuildScraper(source)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	var movies []model.Movie
	s.db.Where("collection_id = 0 AND scrape_source_id LIKE ?", "tmdb:%").Order("id ASC").Find(&movies)
	checked, updated, failed := 0, 0, 0
	firstErr := ""
	for i := range movies {
		movie := &movies[i]
		rawID := strings.TrimSpace(strings.TrimPrefix(movie.ScrapeSourceID, "tmdb:"))
		if rawID == "" {
			continue
		}
		if _, parseErr := strconv.Atoi(rawID); parseErr != nil {
			continue
		}
		checked++
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		result, fetchErr := scraper.Fetch(ctx, providers.ScrapeQuery{Title: movie.Title, Code: movie.Code}, rawID)
		cancel()
		if fetchErr != nil {
			failed++
			if firstErr == "" {
				firstErr = fetchErr.Error()
			}
			continue
		}
		collection, saveErr := s.findOrCreateCollection(source.Type, result)
		if saveErr != nil {
			failed++
			if firstErr == "" {
				firstErr = saveErr.Error()
			}
			continue
		}
		if collection == nil {
			continue
		}
		if err := s.db.Model(movie).Update("collection_id", collection.ID).Error; err != nil {
			failed++
			if firstErr == "" {
				firstErr = err.Error()
			}
			continue
		}
		updated++
	}
	message := fmt.Sprintf("已检查 %d 部影片，更新 %d 部合集信息", checked, updated)
	if failed > 0 {
		message += fmt.Sprintf("，%d 部请求失败", failed)
		if firstErr != "" {
			message += "（" + firstErr + "）"
		}
	}
	ok(c, utils.H{"checked": checked, "updated": updated, "failed": failed, "message": message})
}

// findOrCreateCollection 按刮削源与合集来源 ID 查找或创建合集，并将同系列影片归入同一合集。
func (s *Server) findOrCreateCollection(sourceType string, result *providers.ScrapeResult) (*model.Collection, error) {
	name := strings.TrimSpace(result.CollectionName)
	if name == "" {
		return nil, nil
	}
	sourceID := strings.TrimSpace(result.CollectionSourceID)

	s.collectionMu.Lock()
	defer s.collectionMu.Unlock()

	var collection model.Collection
	query := s.db.Where("source = ?", sourceType)
	if sourceID != "" {
		query = query.Where("source_id = ?", sourceID)
	} else {
		query = query.Where("name = ?", name)
	}
	if err := query.First(&collection).Error; err != nil {
		collection = model.Collection{
			Name:     name,
			Overview: strings.TrimSpace(result.CollectionOverview),
			Source:   sourceType,
			SourceID: sourceID,
			Poster:   strings.TrimSpace(result.CollectionPoster),
			Backdrop: strings.TrimSpace(result.CollectionBackdrop),
		}
		if err := s.db.Create(&collection).Error; err != nil {
			return nil, err
		}
		return &collection, nil
	}

	changed := false
	if collection.Name != name {
		collection.Name = name
		changed = true
	}
	if collection.SourceID == "" && sourceID != "" {
		collection.SourceID = sourceID
		changed = true
	}
	if overview := strings.TrimSpace(result.CollectionOverview); overview != "" && collection.Overview != overview {
		collection.Overview = overview
		changed = true
	}
	if poster := strings.TrimSpace(result.CollectionPoster); poster != "" && collection.Poster != poster {
		collection.Poster = poster
		changed = true
	}
	if backdrop := strings.TrimSpace(result.CollectionBackdrop); backdrop != "" && collection.Backdrop != backdrop {
		collection.Backdrop = backdrop
		changed = true
	}
	if changed {
		if err := s.db.Save(&collection).Error; err != nil {
			return nil, err
		}
	}
	return &collection, nil
}
