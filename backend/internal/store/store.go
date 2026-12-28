package store

import (
	"fmt"
	"os"
	"path/filepath"

	"atana/internal/config"
	"atana/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 封装连接与方言信息。
type DB struct {
	*gorm.DB
	Dialect string
}

func Open(cfg *config.Config) (*DB, error) {
	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}
	var dialector gorm.Dialector
	dialect := "sqlite"
	if cfg.MySQLDSN != "" {
		dialector = mysql.Open(cfg.MySQLDSN)
		dialect = "mysql"
	} else {
		if err := os.MkdirAll(filepath.Dir(cfg.SQLitePath), 0o755); err != nil {
			return nil, fmt.Errorf("创建数据目录失败: %w", err)
		}
		dialector = sqlite.Open(cfg.SQLitePath)
	}
	db, err := gorm.Open(dialector, gormCfg)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	if err := db.AutoMigrate(model.All()...); err != nil {
		return nil, fmt.Errorf("迁移数据表失败: %w", err)
	}
	// 兼容旧版本默认配置：api.themoviedb.org 在部分网络下存在 DNS 污染，默认改用 api.tmdb.org。
	_ = db.Model(&model.ScrapeSource{}).
		Where("type = ? AND base_url IN ?", "tmdb", []string{"https://api.themoviedb.org/3", "https://api.themoviedb.org/3/"}).
		Update("base_url", "https://api.tmdb.org/3").Error
	return &DB{DB: db, Dialect: dialect}, nil
}
