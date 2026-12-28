package main

import (
	"context"
	"log"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"atana/internal/api"
	"atana/internal/cache"
	"atana/internal/config"
	"atana/internal/queue"
	"atana/internal/store"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func main() {
	// Windows 注册表中的 MIME 映射可能与浏览器要求不一致（例如 .svg 被识别为 image/svg），
	// 这里显式注册前端静态资源的标准 MIME 类型。
	_ = mime.AddExtensionType(".svg", "image/svg+xml")
	_ = mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
	_ = mime.AddExtensionType(".css", "text/css; charset=utf-8")
	_ = mime.AddExtensionType(".html", "text/html; charset=utf-8")
	_ = mime.AddExtensionType(".json", "application/json")
	_ = mime.AddExtensionType(".ico", "image/x-icon")
	_ = mime.AddExtensionType(".webp", "image/webp")
	_ = mime.AddExtensionType(".woff2", "font/woff2")

	cfg := config.Load()
	db, err := store.Open(cfg)
	if err != nil {
		log.Fatalf("[atana] %v", err)
	}

	var kv cache.Cache
	if cfg.RedisAddr != "" {
		kv = cache.NewRedis(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
	} else {
		kv = cache.NewMemory()
	}
	defer kv.Close()

	var mq queue.Queue
	if cfg.RedisAddr != "" {
		mq = queue.NewAsynq(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
	} else {
		mq = queue.NewMemory()
	}
	defer mq.Close()

	serverAPI := api.New(cfg, db, kv, mq)
	if err := serverAPI.StartWorkers(); err != nil {
		log.Fatalf("[atana] 启动任务消费者失败: %v", err)
	}
	serverAPI.StartLibraryWatchers()

	h := server.Default(server.WithHostPorts(cfg.Addr), server.WithDisablePrintRoute(true))

	// 静态资源：前端构建产物直接由后端托管，未命中时回退到 index.html（History 路由）。
	h.NoRoute(func(ctx context.Context, c *app.RequestContext) {
		path := string(c.Path())
		if strings.HasPrefix(path, "/api") {
			c.JSON(consts.StatusNotFound, utils.H{"error": "接口不存在"})
			return
		}
		if _, err := os.Stat(cfg.StaticDir); err != nil {
			c.String(consts.StatusNotFound, "前端尚未构建，请先在 frontend 目录执行 npm run build，或使用 npm run dev 启动开发服务器。")
			return
		}
		clean := filepath.Clean(strings.TrimPrefix(path, "/"))
		if clean == "." || clean == string(filepath.Separator) {
			clean = "index.html"
		}
		full := filepath.Join(cfg.StaticDir, clean)
		if !strings.HasPrefix(full, filepath.Clean(cfg.StaticDir)) {
			c.String(consts.StatusBadRequest, "非法路径")
			return
		}
		c.Header("Cache-Control", "no-cache")
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			c.File(full)
			return
		}
		c.File(filepath.Join(cfg.StaticDir, "index.html"))
	})

	serverAPI.Register(h)

	log.Printf("[atana] 服务启动: http://127.0.0.1%s  数据库=%s  缓存=%s  队列=%s", displayAddr(cfg.Addr), db.Dialect, kv.Name(), mq.Name())
	h.Spin()
}

func displayAddr(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return addr
	}
	return addr
}
