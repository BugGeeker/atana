package api

import (
	"context"
	"fmt"
	"log"
	"path"
	"strings"
	"time"

	"atana/internal/model"
	"atana/internal/providers"
)

// autoScrapeMovie 对新入库影片执行自动刮削：
// 从文件名解析片名与年份，搜索后仅选择标题与年份可靠匹配的候选，不盲取第一条结果。
func (s *Server) autoScrapeMovie(ctx context.Context, movieID uint) error {
	var movie model.Movie
	if err := s.db.First(&movie, movieID).Error; err != nil {
		return nil
	}
	if strings.TrimSpace(movie.ScrapeSourceID) != "" {
		return nil
	}
	if movie.MediaType == "tv" {
		return s.autoScrapeEpisode(ctx, &movie)
	}
	source, err := s.pickScrapeSource(&movie, 0)
	if err != nil {
		log.Printf("[atana] 自动刮削跳过「%s」: %v", movie.Title, err)
		return nil
	}
	scraper, err := providers.BuildScraper(*source)
	if err != nil {
		log.Printf("[atana] 自动刮削跳过「%s」: %v", movie.Title, err)
		return nil
	}
	filename := path.Base(strings.ReplaceAll(movie.FilePath, "\\", "/"))
	_, title, year := parseVideoFilename(filename)
	if strings.TrimSpace(title) == "" {
		title = movie.Title
	}
	query := providers.ScrapeQuery{Code: movie.Code, Title: title, Year: year, SourceURL: movie.ScrapeSourceURL}
	scrapeCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	candidates, err := scraper.Search(scrapeCtx, query)
	if err != nil {
		log.Printf("[atana] 自动刮削搜索失败「%s」(%s): %v", title, year, err)
		return err
	}
	picked := providers.PickBestCandidate(candidates, title, year)
	if picked == nil {
		log.Printf("[atana] 自动刮削跳过「%s」(%s)：未找到可靠匹配的刮削结果", title, year)
		return nil
	}
	result, err := scraper.Fetch(scrapeCtx, query, picked.ID)
	if err != nil {
		log.Printf("[atana] 自动刮削获取详情失败「%s」->「%s」: %v", title, picked.Title, err)
		return err
	}
	if err := s.applyScrapeResult(&movie, source, result); err != nil {
		log.Printf("[atana] 自动刮削保存失败「%s」: %v", title, err)
		return err
	}
	log.Printf("[atana] 自动刮削完成「%s」(%s) -> 「%s」 %s", title, year, movie.Title, movie.ScrapeSourceID)
	return nil
}

// autoScrapeEpisode 对电视剧单集执行自动刮削：按剧名搜索电视剧，再按季集获取单集详情。
func (s *Server) autoScrapeEpisode(ctx context.Context, movie *model.Movie) error {
	label := episodeLabel(movie)
	source, err := s.pickScrapeSource(movie, 0)
	if err != nil {
		log.Printf("[atana] 自动刮削跳过「%s」: %v", label, err)
		return nil
	}
	scraper, err := providers.BuildScraper(*source)
	if err != nil {
		log.Printf("[atana] 自动刮削跳过「%s」: %v", label, err)
		return nil
	}
	title := strings.TrimSpace(movie.Title)
	if title == "" {
		filename := path.Base(strings.ReplaceAll(movie.FilePath, "\\", "/"))
		if parsed, _, _, ok := parseEpisodeInfo(filename); ok {
			title = parsed
		}
	}
	if title == "" {
		log.Printf("[atana] 自动刮削跳过「%s」：无法解析剧名", label)
		return nil
	}
	query := providers.ScrapeQuery{
		Title:     title,
		MediaType: "tv",
		Season:    movie.SeasonNumber,
		Episode:   movie.EpisodeNumber,
		SourceURL: movie.ScrapeSourceURL,
	}
	scrapeCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	candidates, err := scraper.Search(scrapeCtx, query)
	if err != nil {
		log.Printf("[atana] 自动刮削搜索剧集失败「%s」: %v", title, err)
		return err
	}
	picked := providers.PickBestCandidate(candidates, title, "")
	if picked == nil {
		log.Printf("[atana] 自动刮削跳过「%s」：未找到可靠匹配的剧集", label)
		return nil
	}
	result, err := scraper.Fetch(scrapeCtx, query, picked.ID)
	if err != nil {
		log.Printf("[atana] 自动刮削获取剧集详情失败「%s」->「%s」: %v", title, picked.Title, err)
		return err
	}
	if err := s.applyEpisodeScrapeResult(movie, source, result); err != nil {
		log.Printf("[atana] 自动刮削保存失败「%s」: %v", label, err)
		return err
	}
	log.Printf("[atana] 自动刮削完成「%s」->「%s」S%02dE%02d %s", title, movie.Title, movie.SeasonNumber, movie.EpisodeNumber, movie.ScrapeSourceID)
	return nil
}

// autoScrapeSeries 在后台刮削剧集与季元数据，避免阻塞媒体库扫描。
func (s *Server) autoScrapeSeries(ctx context.Context, seriesID uint) error {
	var series model.Series
	if err := s.db.First(&series, seriesID).Error; err != nil {
		return nil
	}
	if strings.TrimSpace(series.ScrapeSourceID) != "" {
		return nil
	}
	label := strings.TrimSpace(series.Title)
	if label == "" {
		return nil
	}
	scrapeCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if _, _, err := s.scrapeSeriesRecord(scrapeCtx, &series, 0, "", ""); err != nil {
		log.Printf("[atana] 自动刮削剧集失败「%s」: %v", label, err)
		return err
	}
	log.Printf("[atana] 自动刮削剧集完成「%s」->「%s」 %s", label, series.Title, series.ScrapeSourceID)
	return nil
}

// episodeLabel 生成日志中使用的单集标识，如「大奉打更人 S01E01」。
func episodeLabel(movie *model.Movie) string {
	label := strings.TrimSpace(movie.Title)
	if movie.SeasonNumber > 0 {
		label = fmt.Sprintf("%s S%02dE%02d", label, movie.SeasonNumber, movie.EpisodeNumber)
	}
	return strings.TrimSpace(label)
}
