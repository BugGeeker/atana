package api

import (
	"context"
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
