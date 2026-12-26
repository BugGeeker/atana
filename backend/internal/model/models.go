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
	ID             uint      `gorm:"primaryKey" json:"id"`
	Name           string    `gorm:"size:128" json:"name"`
	Description    string    `gorm:"size:512" json:"description"`
	StorageID      uint      `gorm:"index" json:"storage_id"`
	RootPath       string    `gorm:"size:512" json:"root_path"`
	ScrapeSourceID uint      `json:"scrape_source_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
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

type Movie struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	LibraryID       uint      `gorm:"index" json:"library_id"`
	Title           string    `gorm:"size:255;index" json:"title"`
	OriginalTitle   string    `gorm:"size:255" json:"original_title"`
	Code            string    `gorm:"size:64;index" json:"code"`
	Cover           string    `gorm:"size:1024" json:"cover"`
	Backdrop        string    `gorm:"size:1024" json:"backdrop"`
	Logo            string    `gorm:"size:1024" json:"logo"`
	Overview        string    `gorm:"type:text" json:"overview"`
	Rating          float64   `json:"rating"`
	ReleaseDate     string    `gorm:"size:32" json:"release_date"`
	Country         string    `gorm:"size:64" json:"country"`
	Certification   string    `gorm:"size:32" json:"certification"`
	ScrapeSource    string    `gorm:"size:64" json:"scrape_source"`
	ScrapeSourceID  string    `gorm:"size:128" json:"scrape_source_id"`
	ScrapeSourceURL string    `gorm:"size:512" json:"scrape_source_url"`
	FilePath        string    `gorm:"size:1024" json:"file_path"`
	FileSize        int64     `json:"file_size"`
	Duration        int       `json:"duration"`
	Width           int       `json:"width"`
	Height          int       `json:"height"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type MovieActor struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	MovieID   uint   `gorm:"index" json:"movie_id"`
	ActorID   uint   `gorm:"index" json:"actor_id"`
	Character string `gorm:"size:128" json:"character"`
	Job       string `gorm:"size:64" json:"job"`
	Order     int    `json:"order"`
}

type Actor struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Avatar       string    `gorm:"size:1024" json:"avatar"`
	NameCN       string    `gorm:"size:128;index" json:"name_cn"`
	NameOriginal string    `gorm:"size:128" json:"name_original"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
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

// All 返回需要自动迁移的全部模型。
func All() []any {
	return []any{
		&User{},
		&Library{},
		&LibraryPermission{},
		&Storage{},
		&Movie{},
		&MovieActor{},
		&Actor{},
		&Category{},
		&MovieCategory{},
		&ScrapeSource{},
		&SubtitleSource{},
		&TranslateProvider{},
		&Subtitle{},
	}
}
