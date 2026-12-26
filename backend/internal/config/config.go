package config

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config 保存 Atana 后端的运行配置，均可通过环境变量覆盖。
type Config struct {
	Addr        string
	MySQLDSN    string
	SQLitePath  string
	RedisAddr   string
	RedisPass   string
	RedisDB     int
	JWTSecret   string
	TokenTTL    time.Duration
	DataDir     string
	StaticDir   string
	ScrapersDir string
	FFmpegPath  string
}

func Load() *Config {
	dataDir := env("ATANA_DATA_DIR", "data")
	cfg := &Config{
		Addr:        env("ATANA_ADDR", ":8888"),
		MySQLDSN:    env("ATANA_MYSQL_DSN", ""),
		SQLitePath:  env("ATANA_SQLITE_PATH", filepath.Join(dataDir, "atana.db")),
		RedisAddr:   env("ATANA_REDIS_ADDR", ""),
		RedisPass:   env("ATANA_REDIS_PASSWORD", ""),
		RedisDB:     0,
		JWTSecret:   env("ATANA_JWT_SECRET", "atana-dev-secret-change-me"),
		TokenTTL:    7 * 24 * time.Hour,
		DataDir:     dataDir,
		StaticDir:   env("ATANA_STATIC_DIR", "./dist"),
		ScrapersDir: env("ATANA_SCRAPERS_DIR", "./scrapers"),
		FFmpegPath:  env("ATANA_FFMPEG", "ffmpeg"),
	}
	if v := os.Getenv("ATANA_REDIS_DB"); v != "" {
		var db int
		for _, ch := range strings.TrimSpace(v) {
			if ch >= '0' && ch <= '9' {
				db = db*10 + int(ch-'0')
			}
		}
		cfg.RedisDB = db
	}
	return cfg
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
