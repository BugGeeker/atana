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
	// MediaType 为 tv 时按电视剧接口搜索与获取详情；为空或 movie 时按影片处理。
	MediaType string
	Season    int
	Episode   int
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
	// Collection 字段来自刮削源的系列/合集元数据（如 TMDB belongs_to_collection）。
	CollectionSourceID string `json:"collection_source_id,omitempty"`
	CollectionName     string `json:"collection_name,omitempty"`
	CollectionOverview string `json:"collection_overview,omitempty"`
	CollectionPoster   string `json:"collection_poster,omitempty"`
	CollectionBackdrop string `json:"collection_backdrop,omitempty"`
	// 剧集相关字段：电视剧详情会带上剧集级信息，并尽量补充单集标题、简介与剧照。
	MediaType       string `json:"media_type,omitempty"`
	SeasonNumber    int    `json:"season_number,omitempty"`
	EpisodeNumber   int    `json:"episode_number,omitempty"`
	EpisodeTitle    string `json:"episode_title,omitempty"`
	EpisodeOverview string `json:"episode_overview,omitempty"`
	EpisodeStill    string `json:"episode_still,omitempty"`
	EpisodeAirDate  string `json:"episode_air_date,omitempty"`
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

// ScrapedSeason 描述刮削源返回的季元数据。
type ScrapedSeason struct {
	Number   int    `json:"number"`
	Title    string `json:"title"`
	Overview string `json:"overview"`
	Poster   string `json:"poster"`
	AirDate  string `json:"air_date"`
}

// SeasonScraper 由支持季元数据的刮削源实现，用于补充季标题、简介与海报。
type SeasonScraper interface {
	FetchSeason(ctx context.Context, candidateID string, seasonNumber int) (*ScrapedSeason, error)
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
	BelongsToCollection *struct {
		ID           int    `json:"id"`
		Name         string `json:"name"`
		PosterPath   string `json:"poster_path"`
		BackdropPath string `json:"backdrop_path"`
	} `json:"belongs_to_collection"`
}

func (t *tmdbScraper) Search(ctx context.Context, q ScrapeQuery) ([]ScrapeCandidate, error) {
	primary := strings.TrimSpace(q.Title)
	if primary == "" {
		primary = strings.TrimSpace(q.Code)
	}
	if primary == "" {
		return nil, errors.New("缺少片名或影片代码")
	}
	mediaType := normalizeMediaType(q.MediaType)
	keywords := []string{primary}
	// 片名与代码并存时，先按片名搜索，没有结果再回退到代码搜索。
	if code := strings.TrimSpace(q.Code); code != "" && !strings.EqualFold(code, primary) {
		keywords = append(keywords, code)
	}
	for _, keyword := range keywords {
		items, err := t.searchKeyword(ctx, keyword, mediaType)
		if err != nil {
			return nil, err
		}
		if len(items) > 0 {
			return items, nil
		}
	}
	return []ScrapeCandidate{}, nil
}

// searchKeyword 按媒体类型调用 TMDB 的影片或电视剧搜索接口，并统一转换为候选结构。
func (t *tmdbScraper) searchKeyword(ctx context.Context, keyword, mediaType string) ([]ScrapeCandidate, error) {
	var search struct {
		Results []struct {
			ID            int     `json:"id"`
			Title         string  `json:"title"`
			Name          string  `json:"name"`
			OriginalTitle string  `json:"original_title"`
			OriginalName  string  `json:"original_name"`
			Overview      string  `json:"overview"`
			PosterPath    string  `json:"poster_path"`
			VoteAverage   float64 `json:"vote_average"`
			ReleaseDate   string  `json:"release_date"`
			FirstAirDate  string  `json:"first_air_date"`
		} `json:"results"`
	}
	endpoint := "/search/movie"
	if mediaType == "tv" {
		endpoint = "/search/tv"
	}
	if err := t.get(ctx, endpoint, url.Values{"query": {keyword}, "include_adult": {"true"}}, &search); err != nil {
		return nil, err
	}
	items := make([]ScrapeCandidate, 0, len(search.Results))
	for _, item := range search.Results {
		if item.ID == 0 {
			continue
		}
		title := item.Title
		originalTitle := item.OriginalTitle
		date := item.ReleaseDate
		link := "movie"
		if mediaType == "tv" {
			title = item.Name
			originalTitle = item.OriginalName
			date = item.FirstAirDate
			link = "tv"
		}
		year := ""
		if len(date) >= 4 {
			year = date[:4]
		}
		cover := ""
		if item.PosterPath != "" {
			cover = t.imageBase + "w342" + item.PosterPath
		}
		items = append(items, ScrapeCandidate{
			ID:            strconv.Itoa(item.ID),
			Title:         title,
			OriginalTitle: originalTitle,
			Year:          year,
			Overview:      item.Overview,
			Cover:         cover,
			Rating:        item.VoteAverage,
			SourceURL:     fmt.Sprintf("https://www.themoviedb.org/%s/%d", link, item.ID),
		})
	}
	return items, nil
}

func (t *tmdbScraper) Fetch(ctx context.Context, q ScrapeQuery, candidateID string) (*ScrapeResult, error) {
	id, err := strconv.Atoi(strings.TrimSpace(candidateID))
	if err != nil || id <= 0 {
		return nil, errors.New("无效的 TMDB 影片 ID")
	}
	if normalizeMediaType(q.MediaType) == "tv" {
		return t.fetchTVDetail(ctx, id, q.Season, q.Episode)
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
	if collection := detail.BelongsToCollection; collection != nil && collection.ID > 0 && strings.TrimSpace(collection.Name) != "" {
		result.CollectionSourceID = strconv.Itoa(collection.ID)
		result.CollectionName = strings.TrimSpace(collection.Name)
		if collection.PosterPath != "" {
			result.CollectionPoster = t.imageBase + "w500" + collection.PosterPath
		}
		if collection.BackdropPath != "" {
			result.CollectionBackdrop = t.imageBase + "w1280" + collection.BackdropPath
		}
		// belongs_to_collection 不包含简介，需额外请求合集详情获取。
		var collectionDetail struct {
			Overview string `json:"overview"`
		}
		if err := t.get(ctx, fmt.Sprintf("/collection/%d", collection.ID), nil, &collectionDetail); err == nil {
			result.CollectionOverview = strings.TrimSpace(collectionDetail.Overview)
		}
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

// normalizeMediaType 归一化媒体类型，仅 tv 走电视剧接口，其余按影片处理。
func normalizeMediaType(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "tv") {
		return "tv"
	}
	return "movie"
}

type tmdbTVDetail struct {
	ID                  int      `json:"id"`
	Name                string   `json:"name"`
	OriginalName        string   `json:"original_name"`
	Overview            string   `json:"overview"`
	PosterPath          string   `json:"poster_path"`
	BackdropPath        string   `json:"backdrop_path"`
	VoteAverage         float64  `json:"vote_average"`
	FirstAirDate        string   `json:"first_air_date"`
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
	ContentRatings struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Rating  string `json:"rating"`
		} `json:"results"`
	} `json:"content_ratings"`
	Images struct {
		Logos []struct {
			FilePath string `json:"file_path"`
			Lang     string `json:"iso_639_1"`
		} `json:"logos"`
	} `json:"images"`
}

// fetchTVDetail 获取 TMDB 电视剧详情，并在已知季集时补充单集标题、简介与剧照。
func (t *tmdbScraper) fetchTVDetail(ctx context.Context, tvID, season, episode int) (*ScrapeResult, error) {
	var detail tmdbTVDetail
	appendParts := []string{"credits", "content_ratings", "images"}
	if err := t.get(ctx, fmt.Sprintf("/tv/%d", tvID), url.Values{"append_to_response": {strings.Join(appendParts, ",")}}, &detail); err != nil {
		return nil, err
	}
	result := &ScrapeResult{
		MediaType:     "tv",
		Title:         detail.Name,
		OriginalTitle: detail.OriginalName,
		Rating:        detail.VoteAverage,
		ReleaseDate:   detail.FirstAirDate,
		Overview:      detail.Overview,
		SourceURL:     fmt.Sprintf("https://www.themoviedb.org/tv/%d", detail.ID),
		SourceID:      fmt.Sprintf("tmdb:tv:%d", detail.ID),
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
	priority := map[string]int{"CN": 0, "US": 1, "JP": 2, "GB": 3}
	bestRank := 99
	for _, entry := range detail.ContentRatings.Results {
		if strings.TrimSpace(entry.Rating) == "" {
			continue
		}
		rank, ok := priority[entry.Country]
		if !ok {
			rank = 10
		}
		if rank < bestRank {
			bestRank = rank
			result.Certification = strings.TrimSpace(entry.Rating)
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
	if season > 0 && episode > 0 {
		var ep struct {
			Name          string  `json:"name"`
			Overview      string  `json:"overview"`
			AirDate       string  `json:"air_date"`
			StillPath     string  `json:"still_path"`
			VoteAverage   float64 `json:"vote_average"`
			SeasonNumber  int     `json:"season_number"`
			EpisodeNumber int     `json:"episode_number"`
		}
		endpoint := fmt.Sprintf("/tv/%d/season/%d/episode/%d", tvID, season, episode)
		if err := t.get(ctx, endpoint, nil, &ep); err == nil {
			result.SeasonNumber = season
			result.EpisodeNumber = episode
			result.EpisodeTitle = strings.TrimSpace(ep.Name)
			result.EpisodeOverview = strings.TrimSpace(ep.Overview)
			result.EpisodeAirDate = strings.TrimSpace(ep.AirDate)
			if ep.StillPath != "" {
				result.EpisodeStill = t.imageBase + "w300" + ep.StillPath
			}
		}
	}
	return result, nil
}

// FetchSeason 获取 TMDB 指定季的标题、简介、海报与首播日期。
func (t *tmdbScraper) FetchSeason(ctx context.Context, candidateID string, seasonNumber int) (*ScrapedSeason, error) {
	id, err := strconv.Atoi(strings.TrimSpace(candidateID))
	if err != nil || id <= 0 || seasonNumber <= 0 {
		return nil, errors.New("无效的 TMDB 剧集 ID 或季号")
	}
	var detail struct {
		Name         string `json:"name"`
		Overview     string `json:"overview"`
		PosterPath   string `json:"poster_path"`
		AirDate      string `json:"air_date"`
		SeasonNumber int    `json:"season_number"`
	}
	if err := t.get(ctx, fmt.Sprintf("/tv/%d/season/%d", id, seasonNumber), nil, &detail); err != nil {
		return nil, err
	}
	result := &ScrapedSeason{
		Number:   seasonNumber,
		Title:    strings.TrimSpace(detail.Name),
		Overview: strings.TrimSpace(detail.Overview),
		AirDate:  strings.TrimSpace(detail.AirDate),
	}
	if detail.PosterPath != "" {
		result.Poster = t.imageBase + "w500" + detail.PosterPath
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

func (t *tvdbScraper) Fetch(ctx context.Context, q ScrapeQuery, candidateID string) (*ScrapeResult, error) {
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
		MediaType:     "tv",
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
	// 已知季集时补充单集标题、简介与剧照，便于单集记录展示。
	if q.Season > 0 && q.Episode > 0 {
		var episodes struct {
			Data struct {
				Episodes []struct {
					Name         string `json:"name"`
					Overview     string `json:"overview"`
					Image        string `json:"image"`
					Aired        string `json:"aired"`
					Number       int    `json:"number"`
					SeasonNumber int    `json:"seasonNumber"`
				} `json:"episodes"`
			} `json:"data"`
		}
		endpoint := fmt.Sprintf("%s/series/%s/episodes/default?season=%d&episodeNumber=%d&page=0",
			t.baseURL, url.PathEscape(seriesID), q.Season, q.Episode)
		if err := httpJSON(ctx, http.MethodGet, endpoint, headers, nil, &episodes); err == nil {
			result.SeasonNumber = q.Season
			result.EpisodeNumber = q.Episode
			for _, ep := range episodes.Data.Episodes {
				if ep.Number != q.Episode {
					continue
				}
				result.EpisodeTitle = strings.TrimSpace(ep.Name)
				result.EpisodeOverview = strings.TrimSpace(ep.Overview)
				result.EpisodeAirDate = strings.TrimSpace(ep.Aired)
				result.EpisodeStill = strings.TrimSpace(ep.Image)
				break
			}
		}
	}
	return result, nil
}

// FetchSeason 从 TheTvDB 的剧集扩展信息中读取指定季的名称与海报。
func (t *tvdbScraper) FetchSeason(ctx context.Context, candidateID string, seasonNumber int) (*ScrapedSeason, error) {
	seriesID := strings.TrimSpace(candidateID)
	if seriesID == "" || seasonNumber <= 0 {
		return nil, errors.New("无效的 TheTvDB 剧集 ID 或季号")
	}
	token, err := t.login(ctx)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{"Authorization": "Bearer " + token, "Accept": "application/json"}
	var detail struct {
		Data struct {
			Seasons []struct {
				Number int    `json:"number"`
				Name   string `json:"name"`
				Image  string `json:"image"`
			} `json:"seasons"`
		} `json:"data"`
	}
	if err := httpJSON(ctx, http.MethodGet, t.baseURL+"/series/"+url.PathEscape(seriesID)+"/extended", headers, nil, &detail); err != nil {
		return nil, err
	}
	for _, season := range detail.Data.Seasons {
		if season.Number != seasonNumber {
			continue
		}
		return &ScrapedSeason{Number: seasonNumber, Title: strings.TrimSpace(season.Name), Poster: strings.TrimSpace(season.Image)}, nil
	}
	return nil, fmt.Errorf("TheTvDB 中未找到第 %d 季", seasonNumber)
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
