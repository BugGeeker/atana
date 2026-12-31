package api

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"atana/internal/model"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// favoriteItemDTO 是收藏聚合接口返回的统一条目，前端按 type 区分卡片样式与跳转目标。
type favoriteItemDTO struct {
	Type          string     `json:"type"`
	ID            uint       `json:"id"`
	Title         string     `json:"title"`
	Subtitle      string     `json:"subtitle"`
	Cover         string     `json:"cover"`
	FavoritedAt   *time.Time `json:"favorited_at"`
	SeriesID      uint       `json:"series_id,omitempty"`
	SeasonNumber  int        `json:"season_number,omitempty"`
	EpisodeNumber int        `json:"episode_number,omitempty"`
	EpisodeTitle  string     `json:"episode_title,omitempty"`
	SeasonCount   int64      `json:"season_count,omitempty"`
	EpisodeCount  int64      `json:"episode_count,omitempty"`
	NameCN        string     `json:"name_cn,omitempty"`
	NameOriginal  string     `json:"name_original,omitempty"`
	MovieCount    int64      `json:"movie_count,omitempty"`
}

func favoriteTypeRank(kind string) int {
	switch kind {
	case "movie":
		return 0
	case "series":
		return 1
	case "episode":
		return 2
	default:
		return 3
	}
}

// favoriteTime 返回收藏时间；历史数据没有 favorited_at 时回退到记录更新时间。
func favoriteTime(value *time.Time, fallback time.Time) time.Time {
	if value != nil {
		return *value
	}
	return fallback
}

// listFavorites 聚合返回当前用户收藏的电影、电视剧、剧集单集与演员，并支持按收藏时间、类型、名称排序。
func (s *Server) listFavorites(c *app.RequestContext) {
	user := currentUser(c)
	libraryIDs, all := s.accessibleLibraryIDs(user)
	canSeeMedia := all || len(libraryIDs) > 0

	items := make([]favoriteItemDTO, 0)

	if canSeeMedia {
		var movies []model.Movie
		query := s.db.Model(&model.Movie{}).Where("favorite = ?", true)
		if !all {
			query = query.Where("library_id IN ?", libraryIDs)
		}
		if err := query.Order("updated_at DESC, id DESC").Find(&movies).Error; err != nil {
			fail(c, consts.StatusInternalServerError, "查询收藏影片失败: "+err.Error())
			return
		}
		for _, movie := range movies {
			at := favoriteTime(movie.FavoritedAt, movie.UpdatedAt)
			if movie.MediaType == "tv" {
				title := strings.TrimSpace(movie.EpisodeTitle)
				if title == "" {
					title = movie.Title
				}
				items = append(items, favoriteItemDTO{
					Type:          "episode",
					ID:            movie.ID,
					Title:         title,
					Subtitle:      fmt.Sprintf("第 %d 季 · 第 %d 集", movie.SeasonNumber, movie.EpisodeNumber),
					Cover:         movie.Cover,
					FavoritedAt:   &at,
					SeriesID:      movie.SeriesID,
					SeasonNumber:  movie.SeasonNumber,
					EpisodeNumber: movie.EpisodeNumber,
					EpisodeTitle:  movie.EpisodeTitle,
				})
				continue
			}
			subtitle := strings.TrimSpace(movie.ReleaseDate)
			if subtitle == "" {
				subtitle = "电影"
			}
			items = append(items, favoriteItemDTO{
				Type:        "movie",
				ID:          movie.ID,
				Title:       movie.Title,
				Subtitle:    subtitle,
				Cover:       movie.Cover,
				FavoritedAt: &at,
			})
		}
	}

	if canSeeMedia {
		var seriesList []model.Series
		query := s.db.Model(&model.Series{}).Where("favorite = ?", true)
		if !all {
			query = query.Where("library_id IN ?", libraryIDs)
		}
		if err := query.Order("updated_at DESC, id DESC").Find(&seriesList).Error; err != nil {
			fail(c, consts.StatusInternalServerError, "查询收藏电视剧失败: "+err.Error())
			return
		}
		if len(seriesList) > 0 {
			seriesIDs := make([]uint, 0, len(seriesList))
			for _, series := range seriesList {
				seriesIDs = append(seriesIDs, series.ID)
			}
			type seriesCountRow struct {
				SeriesID     uint
				EpisodeCount int64
				SeasonCount  int64
			}
			var rows []seriesCountRow
			s.db.Model(&model.Movie{}).
				Select("series_id, COUNT(*) AS episode_count, COUNT(DISTINCT season_number) AS season_count").
				Where("series_id IN ?", seriesIDs).
				Group("series_id").
				Scan(&rows)
			countMap := map[uint]seriesCountRow{}
			for _, row := range rows {
				countMap[row.SeriesID] = row
			}
			for _, series := range seriesList {
				at := favoriteTime(series.FavoritedAt, series.UpdatedAt)
				row := countMap[series.ID]
				items = append(items, favoriteItemDTO{
					Type:         "series",
					ID:           series.ID,
					Title:        series.Title,
					Subtitle:     fmt.Sprintf("%d 季 · %d 集", row.SeasonCount, row.EpisodeCount),
					Cover:        series.Cover,
					FavoritedAt:  &at,
					SeasonCount:  row.SeasonCount,
					EpisodeCount: row.EpisodeCount,
				})
			}
		}
	}

	var actors []model.Actor
	if err := s.db.Model(&model.Actor{}).Where("favorite = ?", true).Order("updated_at DESC, id DESC").Find(&actors).Error; err != nil {
		fail(c, consts.StatusInternalServerError, "查询收藏演员失败: "+err.Error())
		return
	}
	if len(actors) > 0 {
		actorIDs := make([]uint, 0, len(actors))
		for _, actor := range actors {
			actorIDs = append(actorIDs, actor.ID)
		}
		type actorCountRow struct {
			ActorID    uint
			MovieCount int64
		}
		var rows []actorCountRow
		countQuery := s.db.Model(&model.MovieActor{}).
			Select("actor_id, COUNT(DISTINCT movie_id) AS movie_count").
			Where("actor_id IN ?", actorIDs)
		if !all {
			accessible := s.db.Model(&model.Movie{}).Select("id")
			if len(libraryIDs) > 0 {
				accessible = accessible.Where("library_id IN ?", libraryIDs)
			} else {
				accessible = accessible.Where("1 = 0")
			}
			countQuery = countQuery.Where("movie_id IN (?)", accessible)
		}
		countQuery.Group("actor_id").Scan(&rows)
		countMap := map[uint]int64{}
		for _, row := range rows {
			countMap[row.ActorID] = row.MovieCount
		}
		for _, actor := range actors {
			at := favoriteTime(actor.FavoritedAt, actor.UpdatedAt)
			title := actor.NameCN
			if strings.TrimSpace(title) == "" {
				title = actor.NameOriginal
			}
			items = append(items, favoriteItemDTO{
				Type:         "actor",
				ID:           actor.ID,
				Title:        title,
				Subtitle:     fmt.Sprintf("%d 部影片", countMap[actor.ID]),
				Cover:        actor.Avatar,
				FavoritedAt:  &at,
				NameCN:       actor.NameCN,
				NameOriginal: actor.NameOriginal,
				MovieCount:   countMap[actor.ID],
			})
		}
	}

	counts := map[string]int{"all": len(items), "movie": 0, "series": 0, "episode": 0, "actor": 0}
	for _, item := range items {
		counts[item.Type]++
	}

	// 按分类过滤时仍返回全部分类的统计，供前端 tab 角标使用。
	if filterType := strings.ToLower(strings.TrimSpace(c.Query("type"))); filterType != "" && filterType != "all" {
		filtered := make([]favoriteItemDTO, 0, len(items))
		for _, item := range items {
			if item.Type == filterType {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	sortKey := strings.ToLower(strings.TrimSpace(c.Query("sort")))
	asc := strings.EqualFold(strings.TrimSpace(c.Query("order")), "asc")
	timeOf := func(item favoriteItemDTO) time.Time {
		if item.FavoritedAt != nil {
			return *item.FavoritedAt
		}
		return time.Time{}
	}
	switch sortKey {
	case "name", "title":
		sort.SliceStable(items, func(i, j int) bool {
			a, b := strings.ToLower(items[i].Title), strings.ToLower(items[j].Title)
			if a != b {
				if asc {
					return a < b
				}
				return a > b
			}
			if ra, rb := favoriteTypeRank(items[i].Type), favoriteTypeRank(items[j].Type); ra != rb {
				return ra < rb
			}
			return items[i].ID < items[j].ID
		})
	case "type":
		sort.SliceStable(items, func(i, j int) bool {
			ra, rb := favoriteTypeRank(items[i].Type), favoriteTypeRank(items[j].Type)
			if ra != rb {
				if asc {
					return ra < rb
				}
				return ra > rb
			}
			ti, tj := timeOf(items[i]), timeOf(items[j])
			if !ti.Equal(tj) {
				return ti.After(tj)
			}
			return items[i].ID < items[j].ID
		})
	default:
		sort.SliceStable(items, func(i, j int) bool {
			ti, tj := timeOf(items[i]), timeOf(items[j])
			if !ti.Equal(tj) {
				if asc {
					return ti.Before(tj)
				}
				return ti.After(tj)
			}
			if ra, rb := favoriteTypeRank(items[i].Type), favoriteTypeRank(items[j].Type); ra != rb {
				return ra < rb
			}
			return items[i].ID < items[j].ID
		})
	}

	ok(c, utils.H{"items": items, "total": len(items), "counts": counts})
}
