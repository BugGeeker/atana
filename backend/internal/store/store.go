package store

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"atana/internal/auth"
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
	result := &DB{DB: db, Dialect: dialect}
	if err := result.seed(cfg); err != nil {
		return nil, err
	}
	// 兼容旧版本默认配置：api.themoviedb.org 在部分网络下存在 DNS 污染，默认改用 api.tmdb.org。
	_ = db.Model(&model.ScrapeSource{}).
		Where("type = ? AND base_url IN ?", "tmdb", []string{"https://api.themoviedb.org/3", "https://api.themoviedb.org/3/"}).
		Update("base_url", "https://api.tmdb.org/3").Error
	return result, nil
}

// seed 在空库中写入演示数据，确保开箱即可浏览与操作。
func (d *DB) seed(cfg *config.Config) error {
	var count int64
	if err := d.Model(&model.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("[atana] 初始化演示数据...")

	adminHash, _ := auth.HashPassword("admin123")
	demoHash, _ := auth.HashPassword("demo123")
	admin := model.User{Username: "admin", PasswordHash: adminHash, DisplayName: "管理员", Role: "admin"}
	demo := model.User{Username: "demo", PasswordHash: demoHash, DisplayName: "演示用户", Role: "user"}
	if err := d.Create(&admin).Error; err != nil {
		return err
	}
	if err := d.Create(&demo).Error; err != nil {
		return err
	}

	mediaRoot := filepath.Join(cfg.DataDir, "media")
	_ = os.MkdirAll(filepath.Join(mediaRoot, "示例媒体库"), 0o755)
	_ = os.WriteFile(filepath.Join(mediaRoot, "示例媒体库", ".keep"), []byte("atana"), 0o644)

	storage := model.Storage{
		Name:    "本地存储",
		Type:    "local",
		Config:  map[string]string{"root": mediaRoot},
		Enabled: true,
	}
	if err := d.Create(&storage).Error; err != nil {
		return err
	}

	sources := []model.ScrapeSource{
		{Name: "TheMovieDB", Type: "tmdb", BaseURL: "https://api.tmdb.org/3", Config: map[string]string{"language": "zh-CN"}, Enabled: true, Priority: 1},
		{Name: "TheTvDB", Type: "tvdb", BaseURL: "https://api4.thetvdb.com/v4", Config: map[string]string{"language": "zho"}, Enabled: true, Priority: 2},
		{Name: "CommunityScrapers (Stash)", Type: "stash", Config: map[string]string{"scraper_dir": cfg.ScrapersDir}, Enabled: true, Priority: 3},
	}
	if err := d.Create(&sources).Error; err != nil {
		return err
	}

	subtitleSources := []model.SubtitleSource{
		{Name: "Thunder 迅雷字幕", Type: "thunder", Config: map[string]string{}, Enabled: true},
		{Name: "Subtitle Cat", Type: "subtitlecat", Config: map[string]string{"base_url": "https://subtitlecat.com"}, Enabled: true},
		{Name: "自定义字幕源", Type: "custom", Config: map[string]string{"search_url": "", "api_key": ""}, Enabled: false},
	}
	if err := d.Create(&subtitleSources).Error; err != nil {
		return err
	}

	translators := []model.TranslateProvider{
		{Name: "Google 翻译", Type: "google", Config: map[string]string{}, Enabled: true},
		{Name: "微软翻译", Type: "microsoft", Config: map[string]string{"region": "eastasia"}, Enabled: false},
		{Name: "百度翻译", Type: "baidu", Config: map[string]string{}, Enabled: false},
		{Name: "有道翻译", Type: "youdao", Config: map[string]string{}, Enabled: false},
		{Name: "AI 翻译 (OpenAI 兼容)", Type: "ai", Config: map[string]string{"model": "gpt-4o-mini", "base_url": "https://api.openai.com/v1"}, Enabled: false},
	}
	if err := d.Create(&translators).Error; err != nil {
		return err
	}

	library := model.Library{
		Name:           "示例媒体库",
		Description:    "内置演示媒体库，绑定本地存储",
		StorageID:      storage.ID,
		RootPath:       "示例媒体库",
		ScrapeSourceID: sources[0].ID,
	}
	if err := d.Create(&library).Error; err != nil {
		return err
	}
	library2 := model.Library{
		Name:           "精选 4K 库",
		Description:    "仅管理员与授权用户可见的示例媒体库",
		StorageID:      storage.ID,
		RootPath:       "精选4K",
		ScrapeSourceID: sources[0].ID,
	}
	if err := d.Create(&library2).Error; err != nil {
		return err
	}
	if err := d.Create(&model.LibraryPermission{UserID: demo.ID, LibraryID: library.ID}).Error; err != nil {
		return err
	}

	// 分类：原始分类名（英文）与显示分类名（中文），便于演示翻译能力。
	categoryDefs := []struct {
		raw, display string
		visible      bool
	}{
		{"Sci-Fi", "科幻", true}, {"Adventure", "冒险", true}, {"Animation", "动画", true},
		{"Fantasy", "奇幻", true}, {"Action", "动作", true}, {"Thriller", "惊悚", true},
		{"Drama", "剧情", true}, {"Mystery", "悬疑", true}, {"Romance", "爱情", true},
		{"Family", "家庭", true}, {"Musical", "歌舞", true}, {"Documentary", "纪录片", true},
		{"Crime", "犯罪", true}, {"Horror", "恐怖", false},
	}
	catByName := map[string]model.Category{}
	for _, def := range categoryDefs {
		cat := model.Category{RawName: def.raw, DisplayName: def.display, Visible: def.visible}
		if err := d.Create(&cat).Error; err != nil {
			return err
		}
		catByName[def.raw] = cat
	}

	type actorDef struct {
		nameCN, nameOriginal, avatar string
	}
	actorDefs := []actorDef{
		{"林夏", "Lin Xia", ""},
		{"陈默", "Chen Mo", ""},
		{"佐藤遥", "Haruka Sato", ""},
		{"高桥健", "Ken Takahashi", ""},
		{"艾玛·肖", "Emma Shaw", ""},
		{"诺亚·里德", "Noah Reed", ""},
		{"金秀妍", "Kim Soo-yeon", ""},
		{"朴志勋", "Park Ji-hoon", ""},
		{"莱昂·莫罗", "Léon Moreau", ""},
		{"阿米特·拉奥", "Amit Rao", ""},
		{"苏晴", "Su Qing", ""},
		{"星野葵", "Aoi Hoshino", ""},
	}
	actorByName := map[string]model.Actor{}
	for _, def := range actorDefs {
		actor := model.Actor{NameCN: def.nameCN, NameOriginal: def.nameOriginal, Avatar: def.avatar}
		if err := d.Create(&actor).Error; err != nil {
			return err
		}
		actorByName[def.nameCN] = actor
	}

	now := time.Now()
	type movieDef struct {
		title, original, code, country, cert, overview string
		rating                                         float64
		date                                           string
		genres                                         []string
		cast                                           []struct{ name, character, job string }
		source, sourceID, sourceURL                    string
		libraryID                                      uint
		ageHours                                       int
	}
	movies := []movieDef{
		{
			title: "星际回声", original: "Echoes of the Stars", code: "ATN-001", country: "中国大陆", cert: "PG-13",
			overview: "一支深空探测队在废弃空间站中捕捉到来自母星的旧日信号，队长必须在真相与返航之间做出抉择。",
			rating:   8.2, date: "2024-05-17", genres: []string{"Sci-Fi", "Adventure"},
			cast: []struct{ name, character, job string }{
				{"林夏", "队长 沈岚", "演员"}, {"高桥健", "通讯官 凯", "演员"}, {"陈默", "", "导演"},
			},
			source: "tmdb", sourceID: "tmdb:100001", sourceURL: "https://www.themoviedb.org/movie/100001", libraryID: library.ID, ageHours: 4,
		},
		{
			title: "霓虹港湾", original: "Neon Harbor", code: "ATN-002", country: "日本", cert: "PG",
			overview: "在灯火永不熄灭的海港城市，一名少女与流浪机器人结伴，寻找遗失在潮汐里的记忆碎片。",
			rating:   8.7, date: "2023-11-03", genres: []string{"Animation", "Fantasy"},
			cast: []struct{ name, character, job string }{
				{"佐藤遥", "小凪", "演员"}, {"星野葵", "琉花", "演员"}, {"高桥健", "", "导演"},
			},
			source: "tmdb", sourceID: "tmdb:100002", sourceURL: "https://www.themoviedb.org/movie/100002", libraryID: library.ID, ageHours: 10,
		},
		{
			title: "午夜协议", original: "Midnight Protocol", code: "ATN-003", country: "美国", cert: "R",
			overview: "午夜零点，一套失控的城市安防协议启动了倒计时，退役特工不得不重返他曾背叛的机构。",
			rating:   7.6, date: "2024-08-22", genres: []string{"Action", "Thriller"},
			cast: []struct{ name, character, job string }{
				{"诺亚·里德", "伊森·科尔", "演员"}, {"艾玛·肖", "玛拉", "演员"}, {"陈默", "", "编剧"},
			},
			source: "tmdb", sourceID: "tmdb:100003", sourceURL: "https://www.themoviedb.org/movie/100003", libraryID: library.ID, ageHours: 26,
		},
		{
			title: "最后的灯塔", original: "The Last Lighthouse", code: "ATN-004", country: "英国", cert: "PG-13",
			overview: "孤岛灯塔看守人收到一封来自三十年前的信，信中记录着一场从未被公开的海难。",
			rating:   8.0, date: "2022-09-15", genres: []string{"Drama", "Mystery"},
			cast: []struct{ name, character, job string }{
				{"艾玛·肖", "克莱尔", "演员"}, {"诺亚·里德", "托马斯", "演员"},
			},
			source: "tvdb", sourceID: "tvdb:200001", sourceURL: "https://thetvdb.com/?tab=series&id=200001", libraryID: library.ID, ageHours: 30,
		},
		{
			title: "深海来信", original: "Letters from the Deep", code: "ATN-005", country: "韩国", cert: "PG-13",
			overview: "海洋研究员在深海热泉旁发现一只仍在校准的漂流瓶，瓶中字迹与失踪的恋人如出一辙。",
			rating:   7.9, date: "2023-02-14", genres: []string{"Romance", "Drama"},
			cast: []struct{ name, character, job string }{
				{"金秀妍", "尹海琳", "演员"}, {"朴志勋", "姜宇镇", "演员"},
			},
			source: "tmdb", sourceID: "tmdb:100005", sourceURL: "https://www.themoviedb.org/movie/100005", libraryID: library.ID, ageHours: 52,
		},
		{
			title: "发条花园", original: "Clockwork Garden", code: "ATN-006", country: "法国", cert: "G",
			overview: "一座由发条驱动的秘密花园每年只开放一天，两个孩子决定在闭园前修好停摆多年的中心钟塔。",
			rating:   8.4, date: "2021-12-18", genres: []string{"Animation", "Family"},
			cast: []struct{ name, character, job string }{
				{"莱昂·莫罗", "", "导演"}, {"苏晴", "配音 小满", "演员"},
			},
			source: "stash", sourceID: "stash:community:300001", sourceURL: "https://example.com/scenes/300001", libraryID: library.ID, ageHours: 70,
		},
		{
			title: "沙漠蜃景", original: "Desert Mirage", code: "ATN-007", country: "印度", cert: "PG",
			overview: "一位年迈的向导带着失意的建筑师穿越塔尔沙漠，沿途的村庄正在一一消失。",
			rating:   7.2, date: "2020-06-05", genres: []string{"Musical", "Drama"},
			cast: []struct{ name, character, job string }{
				{"阿米特·拉奥", "向导 巴尔拉姆", "演员"},
			},
			source: "", sourceID: "", sourceURL: "", libraryID: library.ID, ageHours: 96,
		},
		{
			title: "雪线之上", original: "Above the Snow Line", code: "ATN-008", country: "中国大陆", cert: "G",
			overview: "纪录片团队历时三年跟拍高原巡护队，记录他们在雪线之上守护野生动物的日常。",
			rating:   8.9, date: "2024-01-10", genres: []string{"Documentary", "Adventure"},
			cast: []struct{ name, character, job string }{
				{"林夏", "", "导演"}, {"苏晴", "", "编剧"},
			},
			source: "tmdb", sourceID: "tmdb:100008", sourceURL: "https://www.themoviedb.org/movie/100008", libraryID: library.ID, ageHours: 120,
		},
		{
			title: "绯红守夜人", original: "Crimson Night Watch", code: "ATN-009", country: "美国", cert: "R",
			overview: "退休警探在整理旧案卷宗时发现，多起悬案都指向同一家早已倒闭的钟表行。",
			rating:   8.1, date: "2022-04-28", genres: []string{"Crime", "Mystery"},
			cast: []struct{ name, character, job string }{
				{"诺亚·里德", "警探 哈里森", "演员"}, {"艾玛·肖", "法医 琳", "演员"}, {"陈默", "", "导演"},
			},
			source: "", sourceID: "", sourceURL: "", libraryID: library2.ID, ageHours: 140,
		},
		{
			title: "星屑物语", original: "星屑の物語", code: "ATN-010", country: "日本", cert: "PG",
			overview: "每当夏夜流星划过，小镇的旧钟楼便会多出一层，而只有患有夜盲症的少女能看见。",
			rating:   8.5, date: "2023-07-07", genres: []string{"Drama", "Fantasy"},
			cast: []struct{ name, character, job string }{
				{"星野葵", "夜野月", "演员"}, {"佐藤遥", "森川灯", "演员"}, {"高桥健", "", "导演"},
			},
			source: "tmdb", sourceID: "tmdb:100010", sourceURL: "https://www.themoviedb.org/movie/100010", libraryID: library.ID, ageHours: 160,
		},
	}

	for index, def := range movies {
		movie := model.Movie{
			LibraryID:       def.libraryID,
			Title:           def.title,
			OriginalTitle:   def.original,
			Code:            "",
			Cover:           posterPath(index + 1),
			Backdrop:        backdropPath((index % 6) + 1),
			Overview:        def.overview,
			Rating:          def.rating,
			ReleaseDate:     def.date,
			Country:         def.country,
			Certification:   def.cert,
			ScrapeSource:    def.source,
			ScrapeSourceID:  def.sourceID,
			ScrapeSourceURL: def.sourceURL,
		}
		created := now.Add(-time.Duration(def.ageHours) * time.Hour)
		movie.CreatedAt = created
		movie.UpdatedAt = created
		if err := d.Create(&movie).Error; err != nil {
			return err
		}
		for order, member := range def.cast {
			actor, ok := actorByName[member.name]
			if !ok {
				continue
			}
			link := model.MovieActor{MovieID: movie.ID, ActorID: actor.ID, Character: member.character, Job: member.job, Order: order}
			if err := d.Create(&link).Error; err != nil {
				return err
			}
		}
		for _, genre := range def.genres {
			cat, ok := catByName[genre]
			if !ok {
				continue
			}
			_ = d.Create(&model.MovieCategory{MovieID: movie.ID, CategoryID: cat.ID}).Error
		}
	}
	return nil
}

func posterPath(n int) string {
	return fmt.Sprintf("/covers/poster-%d.svg", n)
}

func backdropPath(n int) string {
	return fmt.Sprintf("/covers/backdrop-%d.svg", n)
}
