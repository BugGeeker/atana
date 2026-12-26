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
	"strings"
	"time"

	"atana/internal/model"
)

type ScrapeQuery struct {
	Code      string
	Title     string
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
	Title           string         `json:"title"`
	OriginalTitle   string         `json:"original_title"`
	Cover           string         `json:"cover"`
	Backdrop        string         `json:"backdrop"`
	Logo            string         `json:"logo"`
	Overview        string         `json:"overview"`
	Rating          float64        `json:"rating"`
	ReleaseDate     string         `json:"release_date"`
	Country         string         `json:"country"`
	Certification   string         `json:"certification"`
	Genres          []string       `json:"genres"`
	Actors          []ScrapedActor `json:"actors"`
	SourceURL       string         `json:"source_url"`
	SourceID        string         `json:"source_id"`
}

type Scraper interface {
	Test(ctx context.Context) error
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

type tmdbScraper struct {
	baseURL     string
	apiKey      string
	accessToken string
	language    string
	imageBase   string
}

func newTMDBScraper(src model.ScrapeSource) *tmdbScraper {
	base := strings.TrimRight(src.BaseURL, "/")
	if base == "" {
		base = "https://api.themoviedb.org/3"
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
		apiKey:      src.APIKey,
		accessToken: src.Config["access_token"],
		language:    lang,
		imageBase:   strings.TrimRight(imageBase, "/") + "/",
	}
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
	return httpJSON(ctx, http.MethodGet, t.baseURL+endpoint+"?"+query.Encode(), headers, nil, out)
}

func (t *tmdbScraper) Test(ctx context.Context) error {
	var out struct {
		Results []any `json:"results"`
	}
	return t.get(ctx, "/search/movie", url.Values{"query": {"atana"}, "include_adult": {"false"}}, &out)
}

type tmdbMovieDetail struct {
	ID                  int     `json:"id"`
	Title               string  `json:"title"`
	OriginalTitle       string  `json:"original_title"`
	Overview            string  `json:"overview"`
	PosterPath          string  `json:"poster_path"`
	BackdropPath        string  `json:"backdrop_path"`
	VoteAverage         float64 `json:"vote_average"`
	ReleaseDate         string  `json:"release_date"`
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

func (t *tmdbScraper) Scrape(ctx context.Context, q ScrapeQuery) (*ScrapeResult, error) {
	query := strings.TrimSpace(q.Title)
	if query == "" {
		query = strings.TrimSpace(q.Code)
	}
	if query == "" {
		return nil, errors.New("缺少片名或影片代码")
	}
	candidates := []string{query}
	// 片名与代码并存时，先按片名搜索，再回退到代码搜索。
	if q.Title != "" && q.Code != "" && !strings.EqualFold(q.Title, q.Code) {
		candidates = append(candidates, q.Code)
	}
	var chosen struct {
		ID int `json:"id"`
	}
	for _, candidate := range candidates {
		var search struct {
			Results []struct {
				ID int `json:"id"`
			} `json:"results"`
		}
		err := t.get(ctx, "/search/movie", url.Values{"query": {candidate}, "include_adult": {"true"}}, &search)
		if err != nil {
			return nil, err
		}
		if len(search.Results) > 0 {
			chosen.ID = search.Results[0].ID
			break
		}
	}
	if chosen.ID == 0 {
		return nil, fmt.Errorf("在 TheMovieDB 中未找到 %q 的匹配影片", query)
	}
	var detail tmdbMovieDetail
	appendParts := []string{"credits", "release_dates", "images"}
	err := t.get(ctx, fmt.Sprintf("/movie/%d", chosen.ID), url.Values{"append_to_response": {strings.Join(appendParts, ",")}}, &detail)
	if err != nil {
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

func (t *tvdbScraper) Scrape(ctx context.Context, q ScrapeQuery) (*ScrapeResult, error) {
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
		Data []struct {
			TVDBID    string `json:"tvdb_id"`
			ObjectID  string `json:"objectID"`
			Name      string `json:"name"`
			Overviews struct {
				Text string `json:"text"`
			} `json:"overviews"`
		} `json:"data"`
	}
	endpoint := t.baseURL + "/search?query=" + url.QueryEscape(query) + "&type=series"
	if err := httpJSON(ctx, http.MethodGet, endpoint, headers, nil, &search); err != nil {
		return nil, err
	}
	if len(search.Data) == 0 {
		return nil, fmt.Errorf("在 TheTvDB 中未找到 %q 的匹配剧集", query)
	}
	seriesID := search.Data[0].TVDBID
	if seriesID == "" {
		seriesID = strings.TrimPrefix(search.Data[0].ObjectID, "series-")
	}
	if seriesID == "" {
		return nil, errors.New("TheTvDB 未返回剧集 ID")
	}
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
	if result.Overview == "" {
		result.Overview = search.Data[0].Overviews.Text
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
