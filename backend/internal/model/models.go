package model

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex" json:"username"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	DisplayName  string    `gorm:"size:128" json:"display_name"`
	Role         string    `gorm:"size:16;default:user" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type Library struct {
	ID             uint   `gorm:"primaryKey" json:"id"`
	Name           string `gorm:"size:128" json:"name"`
	Description    string `gorm:"size:512" json:"description"`
	StorageID      uint   `gorm:"index" json:"storage_id"`
	RootPath       string `gorm:"size:512" json:"root_path"`
	ScrapeSourceID uint   `json:"scrape_source_id"`
	// MediaType 区分影片库与电视剧库：movie / tv。电视剧库扫描时按季集解析文件。
	MediaType string    `gorm:"size:16;default:movie" json:"media_type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LibraryPermission struct {
	UserID    uint `gorm:"primaryKey" json:"user_id"`
	LibraryID uint `gorm:"primaryKey" json:"library_id"`
}

type Storage struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	Name      string            `gorm:"size:128" json:"name"`
	Type      string            `gorm:"size:32" json:"type"`
	Config    map[string]string `gorm:"type:text;serializer:json" json:"config"`
	Enabled   bool              `json:"enabled"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type Collection struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:255;index" json:"name"`
	Overview  string    `gorm:"type:text" json:"overview"`
	Source    string    `gorm:"size:32;index" json:"source"`
	SourceID  string    `gorm:"size:128;index" json:"source_id"`
	Poster    string    `gorm:"size:1024" json:"poster"`
	Backdrop  string    `gorm:"size:1024" json:"backdrop"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Movie struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	LibraryID     uint   `gorm:"index" json:"library_id"`
	CollectionID  uint   `gorm:"index" json:"collection_id"`
	Title         string `gorm:"size:255;index" json:"title"`
	OriginalTitle string `gorm:"size:255" json:"original_title"`
	Code          string `gorm:"size:64;index" json:"code"`
	// MediaType 区分普通影片与剧集单集：movie / tv。剧集单集通过 SeriesID 归属到剧集。
	MediaType       string     `gorm:"size:16;index;default:movie" json:"media_type"`
	SeriesID        uint       `gorm:"index" json:"series_id"`
	SeasonNumber    int        `json:"season_number"`
	EpisodeNumber   int        `json:"episode_number"`
	EpisodeTitle    string     `gorm:"size:255" json:"episode_title"`
	Cover           string     `gorm:"size:1024" json:"cover"`
	Backdrop        string     `gorm:"size:1024" json:"backdrop"`
	Logo            string     `gorm:"size:1024" json:"logo"`
	Overview        string     `gorm:"type:text" json:"overview"`
	Rating          float64    `json:"rating"`
	ReleaseDate     string     `gorm:"size:32" json:"release_date"`
	Country         string     `gorm:"size:64" json:"country"`
	Certification   string     `gorm:"size:32" json:"certification"`
	ScrapeSource    string     `gorm:"size:64" json:"scrape_source"`
	ScrapeSourceID  string     `gorm:"size:128" json:"scrape_source_id"`
	ScrapeSourceURL string     `gorm:"size:512" json:"scrape_source_url"`
	FilePath        string     `gorm:"size:1024" json:"file_path"`
	FileSize        int64      `json:"file_size"`
	Duration        int        `json:"duration"`
	Width           int        `json:"width"`
	Height          int        `json:"height"`
	Resolution      string     `gorm:"size:16" json:"resolution"`
	VideoRange      string     `gorm:"size:16" json:"video_range"`
	AudioSpec       string     `gorm:"size:32" json:"audio_spec"`
	SpecsProbed     bool       `gorm:"default:false" json:"-"`
	Watched         bool       `gorm:"default:false" json:"watched"`
	Favorite        bool       `gorm:"default:false" json:"favorite"`
	FavoritedAt     *time.Time `json:"favorited_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PlaybackProgress 保存用户对影片或剧集单集的续播位置。
type PlaybackProgress struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	UserID           uint      `gorm:"uniqueIndex:idx_playback_progress_user_movie,priority:1;index" json:"user_id"`
	MovieID          uint      `gorm:"uniqueIndex:idx_playback_progress_user_movie,priority:2;index" json:"movie_id"`
	Position         float64   `json:"position"`
	Duration         float64   `json:"duration"`
	Status           string    `gorm:"size:16;index" json:"status"`
	SubtitleTrack    string    `gorm:"size:128" json:"subtitle_track"`
	AudioStreamIndex *int      `json:"audio_stream_index"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type MovieActor struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	MovieID   uint   `gorm:"index" json:"movie_id"`
	ActorID   uint   `gorm:"index" json:"actor_id"`
	Character string `gorm:"size:128" json:"character"`
	Job       string `gorm:"size:64" json:"job"`
	Order     int    `json:"order"`
}

// Series 电视剧整体元数据（剧集级），单集文件以 Movie 记录并通过 SeriesID 归属。
type Series struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	LibraryID       uint       `gorm:"index" json:"library_id"`
	Title           string     `gorm:"size:255;index" json:"title"`
	OriginalTitle   string     `gorm:"size:255" json:"original_title"`
	Cover           string     `gorm:"size:1024" json:"cover"`
	Backdrop        string     `gorm:"size:1024" json:"backdrop"`
	Logo            string     `gorm:"size:1024" json:"logo"`
	Overview        string     `gorm:"type:text" json:"overview"`
	Rating          float64    `json:"rating"`
	FirstAirDate    string     `gorm:"size:32" json:"first_air_date"`
	Country         string     `gorm:"size:64" json:"country"`
	Certification   string     `gorm:"size:32" json:"certification"`
	ScrapeSource    string     `gorm:"size:64" json:"scrape_source"`
	ScrapeSourceID  string     `gorm:"size:128;index" json:"scrape_source_id"`
	ScrapeSourceURL string     `gorm:"size:512" json:"scrape_source_url"`
	Watched         bool       `gorm:"default:false" json:"watched"`
	Favorite        bool       `gorm:"default:false" json:"favorite"`
	FavoritedAt     *time.Time `json:"favorited_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// Season 剧集的季元数据，季下的单集仍以 Movie 记录保存。
type Season struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	SeriesID     uint      `gorm:"index" json:"series_id"`
	SeasonNumber int       `gorm:"index" json:"season_number"`
	Title        string    `gorm:"size:255" json:"title"`
	Overview     string    `gorm:"type:text" json:"overview"`
	Poster       string    `gorm:"size:1024" json:"poster"`
	AirDate      string    `gorm:"size:32" json:"air_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type SeriesActor struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	SeriesID  uint   `gorm:"index" json:"series_id"`
	ActorID   uint   `gorm:"index" json:"actor_id"`
	Character string `gorm:"size:128" json:"character"`
	Job       string `gorm:"size:64" json:"job"`
	Order     int    `json:"order"`
}

type SeriesCategory struct {
	SeriesID   uint `gorm:"primaryKey" json:"series_id"`
	CategoryID uint `gorm:"primaryKey" json:"category_id"`
}

type Actor struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Avatar       string     `gorm:"size:1024" json:"avatar"`
	NameCN       string     `gorm:"size:128;index" json:"name_cn"`
	NameOriginal string     `gorm:"size:128" json:"name_original"`
	Overview     string     `gorm:"type:text" json:"overview"`
	Favorite     bool       `gorm:"default:false" json:"favorite"`
	FavoritedAt  *time.Time `json:"favorited_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	RawName     string    `gorm:"size:128;uniqueIndex" json:"raw_name"`
	DisplayName string    `gorm:"size:128" json:"display_name"`
	Visible     bool      `gorm:"default:true" json:"visible"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MovieCategory struct {
	MovieID    uint `gorm:"primaryKey" json:"movie_id"`
	CategoryID uint `gorm:"primaryKey" json:"category_id"`
}

type ScrapeSource struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	Name      string            `gorm:"size:128" json:"name"`
	Type      string            `gorm:"size:32" json:"type"`
	BaseURL   string            `gorm:"size:512" json:"base_url"`
	APIKey    string            `gorm:"size:512" json:"api_key"`
	Config    map[string]string `gorm:"type:text;serializer:json" json:"config"`
	Enabled   bool              `json:"enabled"`
	Priority  int               `json:"priority"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type SubtitleSource struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	Name      string            `gorm:"size:128" json:"name"`
	Type      string            `gorm:"size:32" json:"type"`
	Config    map[string]string `gorm:"type:text;serializer:json" json:"config"`
	Enabled   bool              `json:"enabled"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type TranslateProvider struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	Name      string            `gorm:"size:128" json:"name"`
	Type      string            `gorm:"size:32" json:"type"`
	Config    map[string]string `gorm:"type:text;serializer:json" json:"config"`
	Enabled   bool              `json:"enabled"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type Subtitle struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MovieID   uint      `gorm:"index" json:"movie_id"`
	Title     string    `gorm:"size:255" json:"title"`
	Language  string    `gorm:"size:32" json:"language"`
	Format    string    `gorm:"size:16" json:"format"`
	Source    string    `gorm:"size:64" json:"source"`
	FilePath  string    `gorm:"size:1024" json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// RemovedFile 记录已从媒体库移除但保留在存储中的文件，扫描时跳过，避免影片被重新导入。
type RemovedFile struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	LibraryID uint      `gorm:"index" json:"library_id"`
	FilePath  string    `gorm:"size:1024" json:"file_path"`
	PathHash  string    `gorm:"size:32;uniqueIndex" json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// All 返回需要自动迁移的全部模型。
func All() []any {
	return []any{
		&User{},
		&Library{},
		&LibraryPermission{},
		&Storage{},
		&Collection{},
		&Movie{},
		&PlaybackProgress{},
		&MovieActor{},
		&Series{},
		&Season{},
		&SeriesActor{},
		&SeriesCategory{},
		&Actor{},
		&Category{},
		&MovieCategory{},
		&ScrapeSource{},
		&SubtitleSource{},
		&TranslateProvider{},
		&Subtitle{},
		&RemovedFile{},
	}
}
