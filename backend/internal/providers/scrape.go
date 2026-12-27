package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"atana/internal/model"
)

type ScrapeQuery struct {
	Code      string
	Title     string
	Year      string
	SourceURL string
}

type ScrapedActor struct {
	NameCN       string `json:"name_cn"`
	NameOriginal string `json:"name_original"`
	Avatar       string `json:"avatar"`
	Character    string `json:"character"`
	Job          string `json:"job"`
}

type ScrapeResult struct {
	Title         string         `json:"title"`
	OriginalTitle string         `json:"original_title"`
	Cover         string         `json:"cover"`
	Backdrop      string         `json:"backdrop"`
	Logo          string         `json:"logo"`
	Overview      string         `json:"overview"`
	Rating        float64        `json:"rating"`
	ReleaseDate   string         `json:"release_date"`
	Country       string         `json:"country"`
	Certification string         `json:"certification"`
	Genres        []string       `json:"genres"`
	Actors        []ScrapedActor `json:"actors"`
	SourceURL     string         `json:"source_url"`
	SourceID      string         `json:"source_id"`
}

// ScrapeCandidate 描述刮削源返回的一条搜索结果，用户确认后按 ID 获取完整详情。
type ScrapeCandidate struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"original_title,omitempty"`
	Year          string  `json:"year,omitempty"`
	Overview      string  `json:"overview,omitempty"`
	Cover         string  `json:"cover,omitempty"`
	Rating        float64 `json:"rating,omitempty"`
	SourceURL     string  `json:"source_url,omitempty"`
}

type Scraper interface {
	Test(ctx context.Context) error
	Search(ctx context.Context, q ScrapeQuery) ([]ScrapeCandidate, error)
	Fetch(ctx context.Context, q ScrapeQuery, candidateID string) (*ScrapeResult, error)
	Scrape(ctx context.Context, q ScrapeQuery) (*ScrapeResult, error)
}

func BuildScraper(src model.ScrapeSource) (Scraper, error) {
	switch src.Type {
	case "tmdb":
		return newTMDBScraper(src), nil
	case "tvdb":
		return newTVDBScraper(src), nil
	case "stash":
		return newStashScraper(src), nil
	default:
		return nil, fmt.Errorf("不支持的刮削源类型: %s", src.Type)
	}
}

func httpJSON(ctx context.Context, method, endpoint string, headers map[string]string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		// 避免 URL 中的 api_key 等查询参数随网络错误一起暴露到界面或日志里。
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			if parsed, parseErr := url.Parse(urlErr.URL); parseErr == nil {
				parsed.RawQuery = ""
				urlErr.URL = parsed.String()
			}
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("请求失败(%d): %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// ---------- TheMovieDB ----------

const defaultTMDBBaseURL = "https://api.tmdb.org/3"

type tmdbScraper struct {
	baseURL     string
	fallbackURL string
	apiKey      string
	accessToken string
	language    string
	imageBase   string
}

func newTMDBScraper(src model.ScrapeSource) *tmdbScraper {
	base := strings.TrimRight(src.BaseURL, "/")
	if base == "" {
		base = defaultTMDBBaseURL
	}
	lang := src.Config["language"]
	if lang == "" {
		lang = "zh-CN"
	}
	imageBase := src.Config["image_base"]
	if imageBase == "" {
		imageBase = "https://image.tmdb.org/t/p/"
	}
	return &tmdbScraper{
		baseURL:     base,
		fallbackURL: tmdbAlternateBase(base),
		apiKey:      src.APIKey,
		accessToken: src.Config["access_token"],
		language:    lang,
		imageBase:   strings.TrimRight(imageBase, "/") + "/",
	}
}

// tmdbAlternateBase 在旧默认地址 api.themoviedb.org 无法连接时提供备用地址。
// 该域名在部分网络环境下会被 DNS 污染，导致 TLS 握手失败（EOF）。
func tmdbAlternateBase(base string) string {
	parsed, err := url.Parse(base)
	if err != nil || parsed.Hostname() != "api.themoviedb.org" {
		return ""
	}
	parsed.Scheme = "https"
	parsed.Host = "api.tmdb.org"
	return strings.TrimRight(parsed.String(), "/")
}

func (t *tmdbScraper) get(ctx context.Context, endpoint string, query url.Values, out any) error {
	if t.apiKey == "" && t.accessToken == "" {
		return errors.New("请在刮削源中配置 TMDB API Key 或 Access Token")
	}
	if query == nil {
		query = url.Values{}
	}
	query.Set("language", t.language)
	headers := map[string]string{"Accept": "application/json"}
	if t.accessToken != "" {
		headers["Authorization"] = "Bearer " + t.accessToken
	} else {
		query.Set("api_key", t.apiKey)
	}
	err := httpJSON(ctx, http.MethodGet, t.baseURL+endpoint+"?"+query.Encode(), headers, nil, out)
	if err == nil {
		return nil
	}
	if t.fallbackURL != "" {
		if retryErr := httpJSON(ctx, http.MethodGet, t.fallbackURL+endpoint+"?"+query.Encode(), headers, nil, out); retryErr != nil {
			return fmt.Errorf("%w；备用地址重试失败: %v", err, retryErr)
		}
		return nil
	}
	return err
}

func (t *tmdbScraper) Test(ctx context.Context) error {
	var out struct {
		Results []any `json:"results"`
	}
	return t.get(ctx, "/search/movie", url.Values{"query": {"atana"}, "include_adult": {"false"}}, &out)
}

type tmdbMovieDetail struct {
	ID                  int      `json:"id"`
	Title               string   `json:"title"`
	OriginalTitle       string   `json:"original_title"`
	Overview            string   `json:"overview"`
	PosterPath          string   `json:"poster_path"`
	BackdropPath        string   `json:"backdrop_path"`
	VoteAverage         float64  `json:"vote_average"`
	ReleaseDate         string   `json:"release_date"`
	OriginCountry       []string `json:"origin_country"`
	ProductionCountries []struct {
		Name string `json:"name"`
	} `json:"production_countries"`
	Genres []struct {
		Name string `json:"name"`
	} `json:"genres"`
	Credits struct {
		Cast []struct {
			Name        string `json:"name"`
			Character   string `json:"character"`
			ProfilePath string `json:"profile_path"`
		} `json:"cast"`
		Crew []struct {
			Name        string `json:"name"`
			Job         string `json:"job"`
			ProfilePath string `json:"profile_path"`
		} `json:"crew"`
	} `json:"credits"`
	ReleaseDates struct {
		Results []struct {
			Country      string `json:"iso_3166_1"`
			ReleaseDates []struct {
				Certification string `json:"certification"`
			} `json:"release_dates"`
		} `json:"results"`
	} `json:"release_dates"`
	Images struct {
		Logos []struct {
			FilePath string `json:"file_path"`
			Lang     string `json:"iso_639_1"`
		} `json:"logos"`
	} `json:"images"`
}

func (t *tmdbScraper) Search(ctx context.Context, q ScrapeQuery) ([]ScrapeCandidate, error) {
	primary := strings.TrimSpace(q.Title)
	if primary == "" {
		primary = strings.TrimSpace(q.Code)
	}
	if primary == "" {
		return nil, errors.New("缺少片名或影片代码")
	}
	keywords := []string{primary}
	// 片名与代码并存时，先按片名搜索，没有结果再回退到代码搜索。
	if code := strings.TrimSpace(q.Code); code != "" && !strings.EqualFold(code, primary) {
		keywords = append(keywords, code)
	}
	for _, keyword := range keywords {
		items, err := t.searchKeyword(ctx, keyword)
		if err != nil {
			return nil, err
		}
		if len(items) > 0 {
			return items, nil
		}
	}
	return []ScrapeCandidate{}, nil
}

func (t *tmdbScraper) searchKeyword(ctx context.Context, keyword string) ([]ScrapeCandidate, error) {
	var search struct {
		Results []struct {
			ID            int     `json:"id"`
			Title         string  `json:"title"`
			OriginalTitle string  `json:"original_title"`
			Overview      string  `json:"overview"`
			PosterPath    string  `json:"poster_path"`
			VoteAverage   float64 `json:"vote_average"`
			ReleaseDate   string  `json:"release_date"`
		} `json:"results"`
	}
	if err := t.get(ctx, "/search/movie", url.Values{"query": {keyword}, "include_adult": {"true"}}, &search); err != nil {
		return nil, err
	}
	items := make([]ScrapeCandidate, 0, len(search.Results))
	for _, item := range search.Results {
		if item.ID == 0 {
			continue
		}
		year := ""
		if len(item.ReleaseDate) >= 4 {
			year = item.ReleaseDate[:4]
		}
		cover := ""
		if item.PosterPath != "" {
			cover = t.imageBase + "w342" + item.PosterPath
		}
		items = append(items, ScrapeCandidate{
			ID:            strconv.Itoa(item.ID),
			Title:         item.Title,
			OriginalTitle: item.OriginalTitle,
			Year:          year,
			Overview:      item.Overview,
			Cover:         cover,
			Rating:        item.VoteAverage,
			SourceURL:     fmt.Sprintf("https://www.themoviedb.org/movie/%d", item.ID),
		})
	}
	return items, nil
}

func (t *tmdbScraper) Fetch(ctx context.Context, _ ScrapeQuery, candidateID string) (*ScrapeResult, error) {
	id, err := strconv.Atoi(strings.TrimSpace(candidateID))
	if err != nil || id <= 0 {
		return nil, errors.New("无效的 TMDB 影片 ID")
	}
	return t.fetchDetail(ctx, id)
}

func (t *tmdbScraper) Scrape(ctx context.Context, q ScrapeQuery) (*ScrapeResult, error) {
	items, err := t.Search(ctx, q)
	if err != nil {
		return nil, err
	}
	picked := PickBestCandidate(items, q.Title, q.Year)
	if picked == nil {
		query := strings.TrimSpace(q.Title)
		if query == "" {
			query = strings.TrimSpace(q.Code)
		}
		return nil, fmt.Errorf("在 TheMovieDB 中未找到与 %q 匹配的影片", query)
	}
	return t.Fetch(ctx, q, picked.ID)
}

func (t *tmdbScraper) fetchDetail(ctx context.Context, movieID int) (*ScrapeResult, error) {
	var detail tmdbMovieDetail
	appendParts := []string{"credits", "release_dates", "images"}
	if err := t.get(ctx, fmt.Sprintf("/movie/%d", movieID), url.Values{"append_to_response": {strings.Join(appendParts, ",")}}, &detail); err != nil {
		return nil, err
	}
	result := &ScrapeResult{
		Title:         detail.Title,
		OriginalTitle: detail.OriginalTitle,
		Rating:        detail.VoteAverage,
		ReleaseDate:   detail.ReleaseDate,
		Overview:      detail.Overview,
		SourceURL:     fmt.Sprintf("https://www.themoviedb.org/movie/%d", detail.ID),
		SourceID:      fmt.Sprintf("tmdb:%d", detail.ID),
	}
	if detail.PosterPath != "" {
		result.Cover = t.imageBase + "w500" + detail.PosterPath
	}
	if detail.BackdropPath != "" {
		result.Backdrop = t.imageBase + "w1280" + detail.BackdropPath
	}
	for _, logo := range detail.Images.Logos {
		if logo.FilePath == "" {
			continue
		}
		result.Logo = t.imageBase + "w500" + logo.FilePath
		if logo.Lang == "zh" {
			break
		}
	}
	if len(detail.ProductionCountries) > 0 {
		result.Country = detail.ProductionCountries[0].Name
	} else if len(detail.OriginCountry) > 0 {
		result.Country = detail.OriginCountry[0]
	}
	for _, genre := range detail.Genres {
		if genre.Name != "" {
			result.Genres = append(result.Genres, genre.Name)
		}
	}
	// 分级优先取 CN、US、JP 等地区的认证信息。
	priority := map[string]int{"CN": 0, "US": 1, "JP": 2, "GB": 3}
	bestRank := 99
	for _, entry := range detail.ReleaseDates.Results {
		for _, rd := range entry.ReleaseDates {
			if rd.Certification == "" {
				continue
			}
			rank, ok := priority[entry.Country]
			if !ok {
				rank = 10
			}
			if rank < bestRank {
				bestRank = rank
				result.Certification = rd.Certification
			}
		}
	}
	for index, member := range detail.Credits.Cast {
		if index >= 12 || member.Name == "" {
			break
		}
		avatar := ""
		if member.ProfilePath != "" {
			avatar = t.imageBase + "w185" + member.ProfilePath
		}
		result.Actors = append(result.Actors, ScrapedActor{
			NameCN: member.Name, NameOriginal: member.Name, Avatar: avatar, Character: member.Character, Job: "演员",
		})
	}
	jobMap := map[string]string{"Director": "导演", "Writer": "编剧", "Screenplay": "编剧", "Producer": "制片人"}
	seenJobs := map[string]bool{}
	for _, member := range detail.Credits.Crew {
		job, ok := jobMap[member.Job]
		if !ok || seenJobs[job] || member.Name == "" {
			continue
		}
		seenJobs[job] = true
		avatar := ""
		if member.ProfilePath != "" {
			avatar = t.imageBase + "w185" + member.ProfilePath
		}
		result.Actors = append(result.Actors, ScrapedActor{NameCN: member.Name, NameOriginal: member.Name, Avatar: avatar, Job: job})
	}
	return result, nil
}

// ---------- TheTvDB ----------

type tvdbScraper struct {
	baseURL  string
	apiKey   string
	language string
}

func newTVDBScraper(src model.ScrapeSource) *tvdbScraper {
	base := strings.TrimRight(src.BaseURL, "/")
	if base == "" {
		base = "https://api4.thetvdb.com/v4"
	}
	lang := src.Config["language"]
	if lang == "" {
		lang = "zho"
	}
	return &tvdbScraper{baseURL: base, apiKey: src.APIKey, language: lang}
}

func (t *tvdbScraper) login(ctx context.Context) (string, error) {
	if t.apiKey == "" {
		return "", errors.New("请在刮削源中配置 TheTvDB API Key")
	}
	var out struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := httpJSON(ctx, http.MethodPost, t.baseURL+"/login", map[string]string{"Accept": "application/json"}, map[string]string{"apikey": t.apiKey}, &out); err != nil {
		return "", err
	}
	if out.Data.Token == "" {
		return "", errors.New("TheTvDB 登录失败，未返回令牌")
	}
	return out.Data.Token, nil
}

func (t *tvdbScraper) Test(ctx context.Context) error {
	_, err := t.login(ctx)
	return err
}

type tvdbSearchItem struct {
	TVDBID    string `json:"tvdb_id"`
	ObjectID  string `json:"objectID"`
	Name      string `json:"name"`
	Year      any    `json:"year"`
	Image     string `json:"image"`
	ImageURL  string `json:"image_url"`
	Overview  string `json:"overview"`
	Overviews struct {
		Text string `json:"text"`
	} `json:"overviews"`
}

func (item tvdbSearchItem) seriesID() string {
	if item.TVDBID != "" {
		return item.TVDBID
	}
	return strings.TrimPrefix(item.ObjectID, "series-")
}

func (t *tvdbScraper) Search(ctx context.Context, q ScrapeQuery) ([]ScrapeCandidate, error) {
	query := strings.TrimSpace(q.Title)
	if query == "" {
		query = strings.TrimSpace(q.Code)
	}
	if query == "" {
		return nil, errors.New("缺少片名或影片代码")
	}
	token, err := t.login(ctx)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{"Authorization": "Bearer " + token, "Accept": "application/json"}
	var search struct {
		Data []tvdbSearchItem `json:"data"`
	}
	endpoint := t.baseURL + "/search?query=" + url.QueryEscape(query) + "&type=series"
	if err := httpJSON(ctx, http.MethodGet, endpoint, headers, nil, &search); err != nil {
		return nil, err
	}
	items := make([]ScrapeCandidate, 0, len(search.Data))
	for _, entry := range search.Data {
		seriesID := entry.seriesID()
		if seriesID == "" {
			continue
		}
		overview := strings.TrimSpace(entry.Overview)
		if overview == "" {
			overview = strings.TrimSpace(entry.Overviews.Text)
		}
		cover := entry.ImageURL
		if cover == "" {
			cover = entry.Image
		}
		year := ""
		switch v := entry.Year.(type) {
		case string:
			year = strings.TrimSpace(v)
		case float64:
			year = strconv.FormatInt(int64(v), 10)
		}
		items = append(items, ScrapeCandidate{
			ID:        seriesID,
			Title:     entry.Name,
			Year:      year,
			Overview:  overview,
			Cover:     cover,
			SourceURL: "https://thetvdb.com/?tab=series&id=" + seriesID,
		})
	}
	return items, nil
}

func (t *tvdbScraper) Fetch(ctx context.Context, _ ScrapeQuery, candidateID string) (*ScrapeResult, error) {
	seriesID := strings.TrimSpace(candidateID)
	if seriesID == "" {
		return nil, errors.New("无效的 TheTvDB 剧集 ID")
	}
	token, err := t.login(ctx)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{"Authorization": "Bearer " + token, "Accept": "application/json"}
	var detail struct {
		Data struct {
			Name            string  `json:"name"`
			Overview        string  `json:"overview"`
			Image           string  `json:"image"`
			FirstAired      string  `json:"firstAired"`
			OriginalCountry string  `json:"originalCountry"`
			Score           float64 `json:"score"`
			Genres          []struct {
				Name string `json:"name"`
			} `json:"genres"`
			Characters []struct {
				Name       string `json:"name"`
				PersonName string `json:"personName"`
				Image      string `json:"image"`
				PeopleType string `json:"peopleType"`
			} `json:"characters"`
			ContentRatings []struct {
				Name string `json:"name"`
			} `json:"contentRatings"`
			Translations []struct {
				Language string `json:"language"`
				Overview string `json:"overview"`
				Name     string `json:"name"`
			} `json:"translations"`
		} `json:"data"`
	}
	if err := httpJSON(ctx, http.MethodGet, t.baseURL+"/series/"+url.PathEscape(seriesID)+"/extended", headers, nil, &detail); err != nil {
		return nil, err
	}
	info := detail.Data
	result := &ScrapeResult{
		Title:         info.Name,
		OriginalTitle: info.Name,
		Overview:      info.Overview,
		Cover:         info.Image,
		Rating:        info.Score,
		ReleaseDate:   info.FirstAired,
		Country:       info.OriginalCountry,
		SourceURL:     "https://thetvdb.com/?tab=series&id=" + seriesID,
		SourceID:      "tvdb:" + seriesID,
	}
	for _, translation := range info.Translations {
		if translation.Language == "zho" || translation.Language == "zh" {
			if translation.Name != "" {
				result.Title = translation.Name
			}
			if translation.Overview != "" {
				result.Overview = translation.Overview
			}
		}
	}
	for _, genre := range info.Genres {
		if genre.Name != "" {
			result.Genres = append(result.Genres, genre.Name)
		}
	}
	if len(info.ContentRatings) > 0 {
		result.Certification = info.ContentRatings[0].Name
	}
	for index, member := range info.Characters {
		if index >= 12 {
			break
		}
		name := member.Name
		if name == "" {
			name = member.PersonName
		}
		if name == "" {
			continue
		}
		job := "演员"
		if strings.Contains(strings.ToLower(member.PeopleType), "director") {
			job = "导演"
		}
		result.Actors = append(result.Actors, ScrapedActor{
			NameCN: name, NameOriginal: member.PersonName, Avatar: member.Image, Character: member.Name, Job: job,
		})
	}
	return result, nil
}

func (t *tvdbScraper) Scrape(ctx context.Context, q ScrapeQuery) (*ScrapeResult, error) {
	items, err := t.Search(ctx, q)
	if err != nil {
		return nil, err
	}
	picked := PickBestCandidate(items, q.Title, q.Year)
	if picked == nil {
		query := strings.TrimSpace(q.Title)
		if query == "" {
			query = strings.TrimSpace(q.Code)
		}
		return nil, fmt.Errorf("在 TheTvDB 中未找到与 %q 匹配的剧集", query)
	}
	return t.Fetch(ctx, q, picked.ID)
}
