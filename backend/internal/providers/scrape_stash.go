package providers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"atana/internal/model"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
	"gopkg.in/yaml.v3"
)

// stashScraper 兼容 Stash CommunityScrapers 的 YAML 刮削器定义。
// 支持 sceneByName / sceneByFragment / sceneByURL 中的 scrapeXPath 动作，
// 以及 xPathScrapers.<name>.scene 下的常用字段（Title/Details/Date/Image/Performers/Tags/URL/Rating）。
type stashScraper struct {
	dir     string
	name    string
	baseURL string
	inline  string
}

type stashQueryList []string

func (q *stashQueryList) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		*q = stashQueryList{value.Value}
		return nil
	}
	var list []string
	if err := value.Decode(&list); err != nil {
		return err
	}
	*q = stashQueryList(list)
	return nil
}

type stashAction struct {
	Action  string         `yaml:"action"`
	Scraper string         `yaml:"scraper"`
	Query   stashQueryList `yaml:"query"`
}

type stashFile struct {
	Name            string              `yaml:"name"`
	SceneByName     []stashAction       `yaml:"sceneByName"`
	SceneByFragment []stashAction       `yaml:"sceneByFragment"`
	SceneByURL      []stashAction       `yaml:"sceneByURL"`
	XPathScrapers   map[string]stashDef `yaml:"xPathScrapers"`
}

type stashDef struct {
	Scene map[string]any `yaml:"scene"`
}

func newStashScraper(src model.ScrapeSource) *stashScraper {
	dir := src.Config["scraper_dir"]
	if dir == "" {
		dir = "./scrapers"
	}
	return &stashScraper{dir: dir, name: src.Config["scraper"], baseURL: strings.TrimRight(src.BaseURL, "/"), inline: src.Config["yaml"]}
}

func (s *stashScraper) load() (*stashFile, error) {
	if strings.TrimSpace(s.inline) != "" {
		var file stashFile
		if err := yaml.Unmarshal([]byte(s.inline), &file); err != nil {
			return nil, fmt.Errorf("解析内联刮削器 YAML 失败: %w", err)
		}
		return &file, nil
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("无法读取刮削器目录 %s: %w", s.dir, err)
	}
	var fallback *stashFile
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".yml" && ext != ".yaml" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.dir, entry.Name()))
		if err != nil {
			continue
		}
		var file stashFile
		if err := yaml.Unmarshal(raw, &file); err != nil {
			continue
		}
		if file.Name == "" {
			file.Name = strings.TrimSuffix(entry.Name(), ext)
		}
		if s.name != "" && strings.EqualFold(file.Name, s.name) {
			return &file, nil
		}
		if fallback == nil {
			fallback = &file
		}
	}
	if s.name != "" {
		return nil, fmt.Errorf("刮削器目录中未找到名为 %q 的 YAML 刮削器", s.name)
	}
	if fallback == nil {
		return nil, fmt.Errorf("刮削器目录 %s 中没有可用的 YAML 文件", s.dir)
	}
	return fallback, nil
}

func (s *stashScraper) Test(ctx context.Context) error {
	_, err := s.load()
	return err
}

func (s *stashScraper) Search(ctx context.Context, q ScrapeQuery) ([]ScrapeCandidate, error) {
	result, err := s.Scrape(ctx, q)
	if err != nil {
		return nil, err
	}
	year := ""
	if len(result.ReleaseDate) >= 4 {
		year = result.ReleaseDate[:4]
	}
	return []ScrapeCandidate{{
		ID:            "stash",
		Title:         result.Title,
		OriginalTitle: result.OriginalTitle,
		Year:          year,
		Overview:      result.Overview,
		Cover:         result.Cover,
		Rating:        result.Rating,
		SourceURL:     result.SourceURL,
	}}, nil
}

func (s *stashScraper) Fetch(ctx context.Context, q ScrapeQuery, _ string) (*ScrapeResult, error) {
	return s.Scrape(ctx, q)
}

func (s *stashScraper) Scrape(ctx context.Context, q ScrapeQuery) (*ScrapeResult, error) {
	file, err := s.load()
	if err != nil {
		return nil, err
	}
	filename := q.Code
	if filename == "" {
		filename = q.Title
	}
	actions := file.SceneByName
	if q.Title == "" && len(file.SceneByFragment) > 0 {
		actions = file.SceneByFragment
	}
	if q.SourceURL != "" && len(file.SceneByURL) > 0 {
		actions = file.SceneByURL
	}
	var action *stashAction
	for i := range actions {
		if actions[i].Action == "" || actions[i].Action == "scrapeXPath" {
			action = &actions[i]
			break
		}
	}
	if action == nil {
		return nil, errors.New("刮削器中没有可用的 scrapeXPath 动作")
	}
	def, ok := file.XPathScrapers[action.Scraper]
	if !ok {
		return nil, fmt.Errorf("刮削器中未定义 %q 的 xPathScrapers", action.Scraper)
	}
	queryURL := ""
	if len(action.Query) > 0 {
		queryURL = action.Query[0]
	}
	if queryURL == "" {
		return nil, errors.New("刮削器动作缺少 query 地址")
	}
	replacer := strings.NewReplacer(
		"{filename}", url.QueryEscape(filename),
		"{title}", url.QueryEscape(q.Title),
		"{code}", url.QueryEscape(q.Code),
		"{url}", url.QueryEscape(q.SourceURL),
	)
	queryURL = replacer.Replace(queryURL)
	if strings.HasPrefix(queryURL, "/") && s.baseURL != "" {
		queryURL = s.baseURL + queryURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, queryURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0")
	resp, err := (&http.Client{Timeout: 25 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("刮削请求失败: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	doc, err := htmlquery.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("解析刮削页面失败: %w", err)
	}
	base, _ := url.Parse(queryURL)
	scene := def.Scene
	result := &ScrapeResult{
		Title:       stashString(doc, scene["Title"], base),
		Overview:    stashString(doc, scene["Details"], base),
		ReleaseDate: stashString(doc, scene["Date"], base),
		Cover:       stashString(doc, scene["Image"], base),
		SourceID:    "stash:" + file.Name,
	}
	if backdrop := stashString(doc, scene["Backdrop"], base); backdrop != "" {
		result.Backdrop = backdrop
	}
	if logo := stashString(doc, scene["Logo"], base); logo != "" {
		result.Logo = logo
	}
	if rating := stashString(doc, scene["Rating"], base); rating != "" {
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(strings.Split(rating, " ")[0]), 64); err == nil {
			result.Rating = parsed
		}
	}
	if country := stashString(doc, scene["Country"], base); country != "" {
		result.Country = country
	}
	if rawURL := stashString(doc, scene["URL"], base); rawURL != "" {
		result.SourceURL = rawURL
	} else {
		result.SourceURL = queryURL
	}
	if tags, ok := scene["Tags"].(map[string]any); ok {
		for _, name := range stashStrings(doc, tags["Name"], base) {
			if name != "" {
				result.Genres = append(result.Genres, name)
			}
		}
	} else {
		for _, name := range stashStrings(doc, scene["Tags"], base) {
			if name != "" {
				result.Genres = append(result.Genres, name)
			}
		}
	}
	if performers, ok := scene["Performers"].(map[string]any); ok {
		names := stashStrings(doc, performers["Name"], base)
		images := stashStrings(doc, performers["Image"], base)
		for index, name := range names {
			if name == "" {
				continue
			}
			avatar := ""
			if len(images) == len(names) {
				avatar = images[index]
			} else if index == 0 && len(images) > 0 {
				avatar = images[0]
			}
			result.Actors = append(result.Actors, ScrapedActor{NameCN: name, NameOriginal: name, Avatar: avatar, Job: "演员"})
		}
	}
	if directors, ok := scene["Director"].(map[string]any); ok {
		for _, name := range stashStrings(doc, directors["Name"], base) {
			if name != "" {
				result.Actors = append(result.Actors, ScrapedActor{NameCN: name, NameOriginal: name, Job: "导演"})
			}
		}
	}
	if result.Title == "" && result.Overview == "" && len(result.Actors) == 0 && len(result.Genres) == 0 {
		return nil, errors.New("刮削器未匹配到任何字段，请检查 XPath 选择器或搜索地址")
	}
	return result, nil
}

func selectorOf(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case map[string]any:
		if selector, ok := typed["selector"].(string); ok {
			return selector
		}
	}
	return ""
}

func stashNodes(doc *html.Node, selector string) []*html.Node {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil
	}
	if len(selector) > 0 && (strings.HasPrefix(selector, "//") || strings.HasPrefix(selector, "/") || strings.HasPrefix(selector, "(")) {
		nodes, err := htmlquery.QueryAll(doc, selector)
		if err != nil {
			return nil
		}
		return nodes
	}
	// 兼容 CSS 之外常见的相对路径写法
	nodes, err := htmlquery.QueryAll(doc, selector)
	if err != nil {
		return nil
	}
	return nodes
}

func stashString(doc *html.Node, value any, base *url.URL) string {
	values := stashStrings(doc, value, base)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func stashStrings(doc *html.Node, value any, base *url.URL) []string {
	selector := selectorOf(value)
	if selector == "" {
		return nil
	}
	// 通过拆出属性选择器兼容 //img/@src 这类写法。
	attr := ""
	if idx := strings.LastIndex(selector, "/@"); idx > 0 {
		attr = selector[idx+2:]
		selector = selector[:idx]
	}
	nodes := stashNodes(doc, selector)
	out := make([]string, 0, len(nodes))
	for _, node := range nodes {
		text := ""
		if attr != "" {
			text = htmlquery.SelectAttr(node, attr)
		} else if node.Type == html.ElementNode {
			text = strings.TrimSpace(htmlquery.InnerText(node))
		} else {
			text = strings.TrimSpace(node.Data)
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		if base != nil && (attr == "src" || attr == "href" || strings.Contains(strings.ToLower(attr), "poster")) {
			if parsed, err := url.Parse(text); err == nil {
				text = base.ResolveReference(parsed).String()
			}
		}
		out = append(out, text)
	}
	return out
}
