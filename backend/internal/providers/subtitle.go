package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"atana/internal/model"

	"github.com/antchfx/htmlquery"
)

type SubtitleCandidate struct {
	Title    string `json:"title"`
	Language string `json:"language"`
	Format   string `json:"format"`
	URL      string `json:"url"`
	Score    int    `json:"score"`
	Direct   bool   `json:"direct"`
}

type SubtitleProvider interface {
	Test(ctx context.Context) error
	Search(ctx context.Context, query, language string) ([]SubtitleCandidate, error)
	Fetch(ctx context.Context, candidate SubtitleCandidate) ([]byte, string, error)
}

func BuildSubtitleProvider(src model.SubtitleSource) (SubtitleProvider, error) {
	switch src.Type {
	case "thunder":
		return &thunderProvider{source: src}, nil
	case "subtitlecat":
		return &subtitleCatProvider{source: src}, nil
	case "custom":
		return &customSubtitleProvider{source: src}, nil
	default:
		return nil, fmt.Errorf("不支持的字幕源类型: %s", src.Type)
	}
}

func subtitleHTTPClient() *http.Client {
	return &http.Client{Timeout: 25 * time.Second}
}

func fetchBytes(ctx context.Context, method, endpoint string, headers map[string]string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := subtitleHTTPClient().Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, 0, err
	}
	return body, resp.StatusCode, nil
}

// ---------- Thunder（参考 Emby.Subtitle.ThunderCat 的迅雷字幕接口） ----------

type thunderProvider struct {
	source model.SubtitleSource
}

type thunderResponse struct {
	Code int `json:"code"`
	Data []struct {
		URL       string   `json:"url"`
		Ext       string   `json:"ext"`
		Name      string   `json:"name"`
		Languages []string `json:"languages"`
		Score     int      `json:"score"`
	} `json:"data"`
}

func (t *thunderProvider) endpoint() string {
	if base := t.source.Config["base_url"]; base != "" {
		return strings.TrimRight(base, "/")
	}
	return "https://api-shoulei-ssl.xunlei.com/oracle/subtitle"
}

func (t *thunderProvider) Test(ctx context.Context) error {
	_, status, err := fetchBytes(ctx, http.MethodGet, t.endpoint()+"?name=test", nil)
	if err != nil {
		return err
	}
	if status >= 400 {
		return fmt.Errorf("Thunder 接口返回 HTTP %d", status)
	}
	return nil
}

func (t *thunderProvider) Search(ctx context.Context, query, language string) ([]SubtitleCandidate, error) {
	body, status, err := fetchBytes(ctx, http.MethodGet, t.endpoint()+"?name="+url.QueryEscape(query), nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("Thunder 接口返回 HTTP %d", status)
	}
	var payload thunderResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("解析 Thunder 响应失败: %w", err)
	}
	candidates := make([]SubtitleCandidate, 0, len(payload.Data))
	for _, item := range payload.Data {
		if item.URL == "" {
			continue
		}
		lang := "zh"
		for _, value := range item.Languages {
			if strings.TrimSpace(value) != "" {
				lang = strings.TrimSpace(value)
				break
			}
		}
		format := strings.TrimPrefix(strings.ToLower(item.Ext), ".")
		if format == "" {
			format = "srt"
		}
		candidates = append(candidates, SubtitleCandidate{
			Title: item.Name, Language: lang, Format: format, URL: item.URL, Score: item.Score, Direct: true,
		})
	}
	return candidates, nil
}

func (t *thunderProvider) Fetch(ctx context.Context, candidate SubtitleCandidate) ([]byte, string, error) {
	body, status, err := fetchBytes(ctx, http.MethodGet, candidate.URL, nil)
	if err != nil {
		return nil, "", err
	}
	if status >= 400 {
		return nil, "", fmt.Errorf("下载字幕失败: HTTP %d", status)
	}
	return body, normalizeSubtitleFormat(candidate.Format, candidate.URL), nil
}

// ---------- Subtitle Cat（参考 ThunderCat 的详情页下载链接解析） ----------

type subtitleCatProvider struct {
	source model.SubtitleSource
}

func (s *subtitleCatProvider) baseURL() string {
	if base := s.source.Config["base_url"]; base != "" {
		return strings.TrimRight(base, "/")
	}
	return "https://subtitlecat.com"
}

func (s *subtitleCatProvider) Test(ctx context.Context) error {
	_, status, err := fetchBytes(ctx, http.MethodGet, s.baseURL()+"/index.php?search=test", nil)
	if err != nil {
		return err
	}
	if status >= 400 {
		return fmt.Errorf("Subtitle Cat 返回 HTTP %d", status)
	}
	return nil
}

func (s *subtitleCatProvider) Search(ctx context.Context, query, language string) ([]SubtitleCandidate, error) {
	body, status, err := fetchBytes(ctx, http.MethodGet, s.baseURL()+"/index.php?search="+url.QueryEscape(query), nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("Subtitle Cat 返回 HTTP %d", status)
	}
	doc, err := htmlquery.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	links, _ := htmlquery.QueryAll(doc, "//a[contains(@class,'result')]")
	if len(links) == 0 {
		links, _ = htmlquery.QueryAll(doc, "//a[contains(@href,'/subs/')]")
	}
	base, _ := url.Parse(s.baseURL())
	seen := map[string]bool{}
	candidates := make([]SubtitleCandidate, 0, len(links))
	for _, link := range links {
		href := htmlquery.SelectAttr(link, "href")
		if href == "" || !strings.Contains(href, "/subs/") || seen[href] {
			continue
		}
		seen[href] = true
		resolved := href
		if parsed, err := url.Parse(href); err == nil {
			resolved = base.ResolveReference(parsed).String()
		}
		title := strings.TrimSpace(htmlquery.InnerText(link))
		if title == "" {
			title = path.Base(href)
		}
		lang := language
		if lang == "" {
			lower := strings.ToLower(title)
			switch {
			case strings.Contains(lower, "chinese") || strings.Contains(lower, "zh"):
				lang = "zh"
			case strings.Contains(lower, "english") || strings.Contains(lower, "en"):
				lang = "en"
			default:
				lang = "zh"
			}
		}
		candidates = append(candidates, SubtitleCandidate{Title: title, Language: lang, Format: "srt", URL: resolved, Direct: false})
		if len(candidates) >= 20 {
			break
		}
	}
	return candidates, nil
}

var subtitleLangPattern = regexp.MustCompile(`download_([a-zA-Z-]+)`)

func (s *subtitleCatProvider) Fetch(ctx context.Context, candidate SubtitleCandidate) ([]byte, string, error) {
	detailURL := candidate.URL
	if candidate.Direct {
		body, status, err := fetchBytes(ctx, http.MethodGet, detailURL, nil)
		if err != nil {
			return nil, "", err
		}
		if status >= 400 {
			return nil, "", fmt.Errorf("下载字幕失败: HTTP %d", status)
		}
		return body, normalizeSubtitleFormat(candidate.Format, detailURL), nil
	}
	htmlBody, status, err := fetchBytes(ctx, http.MethodGet, detailURL, nil)
	if err != nil {
		return nil, "", err
	}
	if status >= 400 {
		return nil, "", fmt.Errorf("打开 Subtitle Cat 详情页失败: HTTP %d", status)
	}
	doc, err := htmlquery.Parse(strings.NewReader(string(htmlBody)))
	if err != nil {
		return nil, "", err
	}
	base, _ := url.Parse(detailURL)
	anchors, _ := htmlquery.QueryAll(doc, "//a[@href]")
	downloadURL := ""
	for _, anchor := range anchors {
		href := htmlquery.SelectAttr(anchor, "href")
		lower := strings.ToLower(href)
		if !strings.HasSuffix(lower, ".srt") && !strings.HasSuffix(lower, ".ass") && !strings.HasSuffix(lower, ".vtt") {
			continue
		}
		id := subtitleLangPattern.FindStringSubmatch(htmlquery.SelectAttr(anchor, "id"))
		if len(id) > 1 && (strings.Contains(strings.ToLower(id[1]), "zh") || strings.Contains(strings.ToLower(id[1]), "cn")) {
			downloadURL = href
			break
		}
		if downloadURL == "" {
			downloadURL = href
		}
	}
	if downloadURL == "" {
		return nil, "", errors.New("Subtitle Cat 详情页未找到可下载的字幕文件")
	}
	if parsed, err := url.Parse(downloadURL); err == nil {
		downloadURL = base.ResolveReference(parsed).String()
	}
	body, status, err := fetchBytes(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, "", err
	}
	if status >= 400 {
		return nil, "", fmt.Errorf("下载字幕失败: HTTP %d", status)
	}
	if looksLikeHTML(body) {
		return nil, "", errors.New("字幕源返回了网页而非字幕内容")
	}
	return body, normalizeSubtitleFormat(candidate.Format, downloadURL), nil
}

// ---------- 自定义字幕源 ----------

type customSubtitleProvider struct {
	source model.SubtitleSource
}

func (c *customSubtitleProvider) headers() map[string]string {
	if key := c.source.Config["api_key"]; key != "" {
		return map[string]string{"Authorization": "Bearer " + key}
	}
	return nil
}

func (c *customSubtitleProvider) Test(ctx context.Context) error {
	if strings.TrimSpace(c.source.Config["search_url"]) == "" {
		return errors.New("请配置自定义字幕源的搜索地址模板（包含 {query}）")
	}
	return nil
}

func (c *customSubtitleProvider) Search(ctx context.Context, query, language string) ([]SubtitleCandidate, error) {
	template := strings.TrimSpace(c.source.Config["search_url"])
	if template == "" {
		return nil, errors.New("未配置自定义字幕源搜索地址")
	}
	endpoint := strings.NewReplacer("{query}", url.QueryEscape(query), "{language}", url.QueryEscape(language)).Replace(template)
	body, status, err := fetchBytes(ctx, http.MethodGet, endpoint, c.headers())
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("自定义字幕源返回 HTTP %d", status)
	}
	var items []struct {
		Title    string `json:"title"`
		Language string `json:"language"`
		Format   string `json:"format"`
		URL      string `json:"url"`
		Score    int    `json:"score"`
	}
	if err := json.Unmarshal(body, &items); err != nil {
		var wrapped struct {
			Items []struct {
				Title    string `json:"title"`
				Language string `json:"language"`
				Format   string `json:"format"`
				URL      string `json:"url"`
				Score    int    `json:"score"`
			} `json:"items"`
		}
		if err2 := json.Unmarshal(body, &wrapped); err2 != nil {
			return nil, fmt.Errorf("自定义字幕源返回格式需为 JSON 数组或 {items:[...]}: %w", err)
		}
		items = wrapped.Items
	}
	base, _ := url.Parse(endpoint)
	candidates := make([]SubtitleCandidate, 0, len(items))
	for _, item := range items {
		if item.URL == "" {
			continue
		}
		resolved := item.URL
		if parsed, err := url.Parse(item.URL); err == nil {
			resolved = base.ResolveReference(parsed).String()
		}
		format := item.Format
		if format == "" {
			format = normalizeSubtitleFormat("", resolved)
		}
		lang := item.Language
		if lang == "" {
			lang = language
		}
		candidates = append(candidates, SubtitleCandidate{Title: item.Title, Language: lang, Format: format, URL: resolved, Score: item.Score, Direct: true})
	}
	return candidates, nil
}

func (c *customSubtitleProvider) Fetch(ctx context.Context, candidate SubtitleCandidate) ([]byte, string, error) {
	body, status, err := fetchBytes(ctx, http.MethodGet, candidate.URL, c.headers())
	if err != nil {
		return nil, "", err
	}
	if status >= 400 {
		return nil, "", fmt.Errorf("下载字幕失败: HTTP %d", status)
	}
	return body, normalizeSubtitleFormat(candidate.Format, candidate.URL), nil
}

func normalizeSubtitleFormat(format, rawURL string) string {
	format = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(format)), ".")
	if format == "" {
		if parsed, err := url.Parse(rawURL); err == nil {
			format = strings.TrimPrefix(strings.ToLower(path.Ext(parsed.Path)), ".")
		}
	}
	if format == "" {
		format = "srt"
	}
	return format
}

func looksLikeHTML(body []byte) bool {
	head := strings.ToLower(strings.TrimSpace(string(body[:min(len(body), 256)])))
	return strings.HasPrefix(head, "<!doctype") || strings.HasPrefix(head, "<html")
}

// SRTToVTT 将 SRT 字幕转换为浏览器 <track> 支持的 WebVTT。
func SRTToVTT(content string) string {
	normalized := strings.ReplaceAll(strings.TrimPrefix(content, "\ufeff"), "\r\n", "\n")
	if strings.HasPrefix(strings.TrimSpace(normalized), "WEBVTT") {
		return normalized
	}
	converted := strings.ReplaceAll(normalized, ",", ".")
	return "WEBVTT\n\n" + converted
}
