package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"atana/internal/model"
	"atana/internal/providers"
	"atana/internal/queue"
)

var (
	videoExtensions = map[string]bool{
		".mp4": true, ".mkv": true, ".avi": true, ".mov": true, ".ts": true, ".m2ts": true,
		".wmv": true, ".flv": true, ".rmvb": true, ".webm": true, ".m4v": true, ".mpg": true,
		".strm": true,
	}
	bracketPattern      = regexp.MustCompile(`[\[\(][^\]\)]*[\]\)]`)
	tagBracketPattern   = regexp.MustCompile(`【[^】]*】`)
	cnBracketPattern    = regexp.MustCompile(`（[^）]*）`)
	releaseTagPattern   = regexp.MustCompile(`(?i)(中文字幕|简繁字幕|中字|双语字幕|双字|字幕|无码|無碼|无修|無修正|未删减|无删减|完整版|高清|超清|蓝光|藍光|原盘|原盤|国语|國語|粤语|粵語|双语|雙語|中英|内封|内嵌|修复版|修復版)`)
	releaseTokenPattern = regexp.MustCompile(`(?i)\b(2160p|1080p|720p|480p|4k|8k|uhd|hdr10|hdr|bluray|blu-ray|web-dl|webrip|hdrip|dvdrip|bdrip|remux|x264|x265|h264|h265|hevc|avc|aac|ac3|dts|dts-hd|truehd|atmos|10bit|8bit)\b`)
	yearBracketPattern  = regexp.MustCompile(`[\[\(【（]\s*((?:19|20)\d{2})\s*[\]\)】）]`)
	yearPattern         = regexp.MustCompile(`(?:19|20)\d{2}`)
	// 剧集季集标记：S01E02 / S01.E02 / s1e2，以及「第 2 集」与 EP02 / E02 形式。
	seasonEpisodePattern = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])s(\d{1,2})[\s._-]*e(\d{1,4})(?:[^a-z0-9]|$)`)
	cnEpisodePattern     = regexp.MustCompile(`第\s*(\d{1,4})\s*[集话話期]`)
	episodeOnlyPattern   = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(?:ep|e)(\d{1,4})(?:[^a-z0-9]|$)`)
	// 季目录名：Season 1 / S01 / 第 1 季 / Specials。
	seasonDirPattern = regexp.MustCompile(`(?i)^(?:season[\s._-]*(\d{1,2})|s(\d{1,2})|第\s*(\d{1,2})\s*季|specials?)$`)
	// 仅识别 JAV 影片的番号（如 SSIS-123、FC2-PPV-1234567、259LUXU-1234），普通电影/剧集不生成 code。
	fc2CodePattern        = regexp.MustCompile(`(?i)\bFC2[-_ ]?PPV[-_ ]?(\d{5,8})\b`)
	javCodePattern        = regexp.MustCompile(`(?i)\b([a-z]{2,6})[-_](\d{3,5})\b`)
	numericJavCodePattern = regexp.MustCompile(`(?i)\b(\d{3})([a-z]{2,6})[-_](\d{3,5})\b`)
	compactJavCodePattern = regexp.MustCompile(`(?i)^([a-z]{2,6})(\d{3,5})$`)

	// 影片画质相关标记，用于从文件名推断分辨率、动态范围与音频规格。
	uhdPattern         = regexp.MustCompile(`(?i)(^|[^a-z0-9])(2160p|4k|uhd)([^a-z0-9]|$)`)
	fhdPattern         = regexp.MustCompile(`(?i)(^|[^a-z0-9])1080p([^a-z0-9]|$)`)
	hdPattern          = regexp.MustCompile(`(?i)(^|[^a-z0-9])720p([^a-z0-9]|$)`)
	sdPattern          = regexp.MustCompile(`(?i)(^|[^a-z0-9])480p([^a-z0-9]|$)`)
	dolbyVisionPattern = regexp.MustCompile(`(?i)(^|[^a-z0-9])(dovi|dv)([^a-z0-9]|$)|杜比视界`)
	hdr10PlusPattern   = regexp.MustCompile(`(?i)hdr10\+|hdr10plus`)
	hdrPattern         = regexp.MustCompile(`(?i)(^|[^a-z0-9])(hdr10|hdr)([^a-z0-9]|$)`)
	atmosPattern       = regexp.MustCompile(`(?i)atmos|杜比全景声`)
	truehdPattern      = regexp.MustCompile(`(?i)truehd`)
	dtsHDPattern       = regexp.MustCompile(`(?i)dts[-_ ]?hd`)
	dtsPattern         = regexp.MustCompile(`(?i)(^|[^a-z0-9])dts([^a-z0-9]|$)`)
	ddpPattern         = regexp.MustCompile(`(?i)(^|[^a-z0-9])(ddp|eac3|dd\+)([^a-z0-9]|$)`)
	ac3Pattern         = regexp.MustCompile(`(?i)(^|[^a-z0-9])ac3([^a-z0-9]|$)`)
	aacPattern         = regexp.MustCompile(`(?i)(^|[^a-z0-9])aac([^a-z0-9]|$)`)
)

var nonJAVCodePrefixes = map[string]bool{
	"atn": true, "the": true, "web": true, "dl": true, "bd": true, "hd": true, "dvd": true,
	"rip": true, "vol": true, "part": true, "disc": true, "cd": true, "season": true,
	"episode": true, "ep": true, "no": true, "mv": true, "ost": true, "tv": true,
	"cut": true, "ver": true, "uncut": true, "remux": true, "uhd": true, "hdr": true,
	"bluray": true, "hevc": true, "avc": true, "aac": true, "ac3": true, "dts": true,
	"atmos": true, "ddp": true, "bbc": true, "hbo": true, "nhk": true, "cctv": true,
	"itv": true, "amzn": true, "dsnp": true, "hulu": true,
}

// StartWorkers 注册并启动异步任务消费者（媒体库扫描、刮削等）。
func (s *Server) StartWorkers() error {
	return s.queue.Start(func(ctx context.Context, task queue.Task) error {
		record := s.beginTask(task)
		err := s.runTask(ctx, task)
		s.finishTask(record, err)
		return err
	})
}

// runTask 按任务类型分发执行，任务进度统一由任务列表跟踪。
func (s *Server) runTask(ctx context.Context, task queue.Task) error {
	switch task.Type {
	case "library:scan":
		var payload struct {
			LibraryID uint `json:"library_id"`
		}
		if err := json.Unmarshal(task.Payload, &payload); err != nil {
			return err
		}
		return s.runLibraryScan(ctx, payload.LibraryID)
	case "movie:scrape":
		var payload struct {
			MovieID uint `json:"movie_id"`
		}
		if err := json.Unmarshal(task.Payload, &payload); err != nil {
			return err
		}
		return s.autoScrapeMovie(ctx, payload.MovieID)
	case "series:scrape":
		var payload struct {
			SeriesID uint `json:"series_id"`
		}
		if err := json.Unmarshal(task.Payload, &payload); err != nil {
			return err
		}
		return s.autoScrapeSeries(ctx, payload.SeriesID)
	}
	return nil
}

func isVideoFile(name string) bool {
	return videoExtensions[strings.ToLower(filepath.Ext(name))]
}

func extractYear(base string) string {
	if match := yearBracketPattern.FindStringSubmatch(base); len(match) == 2 {
		return match[1]
	}
	for _, index := range yearPattern.FindAllStringIndex(base, -1) {
		start, end := index[0], index[1]
		if start > 0 {
			prev := base[start-1]
			if (prev >= '0' && prev <= '9') || prev == 'x' || prev == 'X' {
				continue
			}
		}
		if end < len(base) {
			next := base[end]
			if next >= '0' && next <= '9' {
				continue
			}
			switch next {
			case 'p', 'P', 'i', 'I', 'x', 'X', 'k', 'K':
				continue
			}
		}
		return base[start:end]
	}
	return ""
}

// parseJAVCode 从文本中提取 JAV 番号，普通影视名称不会返回结果。
func parseJAVCode(text string) (code, matched string) {
	if match := fc2CodePattern.FindStringSubmatch(text); len(match) == 2 {
		return "FC2-PPV-" + match[1], match[0]
	}
	for _, match := range javCodePattern.FindAllStringSubmatch(text, -1) {
		if nonJAVCodePrefixes[strings.ToLower(match[1])] {
			continue
		}
		return strings.ToUpper(match[1] + "-" + match[2]), match[0]
	}
	if match := numericJavCodePattern.FindStringSubmatch(text); len(match) == 4 {
		return strings.ToUpper(match[1] + match[2] + "-" + match[3]), match[0]
	}
	return "", ""
}

// normalizeJAVCode 校验并规范化番号；不符合番号格式的内容会被拒绝。
func normalizeJAVCode(value string) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", false
	}
	if code, _ := parseJAVCode(trimmed); code != "" {
		return code, true
	}
	if match := compactJavCodePattern.FindStringSubmatch(trimmed); len(match) == 3 {
		if !nonJAVCodePrefixes[strings.ToLower(match[1])] {
			return strings.ToUpper(match[1] + "-" + match[2]), true
		}
	}
	return "", false
}

// cleanupLegacyMovieCodes 清理旧版本为普通影片自动生成的 code，仅保留 JAV 番号。
func (s *Server) cleanupLegacyMovieCodes() {
	var movies []model.Movie
	if err := s.db.Where("code IS NOT NULL AND code <> ''").Find(&movies).Error; err != nil {
		return
	}
	for i := range movies {
		normalized, valid := normalizeJAVCode(movies[i].Code)
		if !valid {
			s.db.Model(&model.Movie{}).Where("id = ?", movies[i].ID).Update("code", "")
			continue
		}
		if normalized != movies[i].Code {
			s.db.Model(&model.Movie{}).Where("id = ?", movies[i].ID).Update("code", normalized)
		}
	}
}

// containsASCIIAlnum 判断文本中是否包含 ASCII 字母或数字。
func containsASCIIAlnum(text string) bool {
	for _, r := range text {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

// cleanTitleBrackets 清理文件名中的发布标记括号：ASCII 括号与【】整体移除；
// 全角括号仅在内容为年份、分辨率或常见发布标记时移除，保留“（上）”这类片名组成部分。
func cleanTitleBrackets(text string) string {
	text = bracketPattern.ReplaceAllString(text, " ")
	text = tagBracketPattern.ReplaceAllString(text, " ")
	return cnBracketPattern.ReplaceAllStringFunc(text, func(segment string) string {
		content := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(segment, "（"), "）"))
		if content == "" || containsASCIIAlnum(content) || releaseTagPattern.MatchString(content) {
			return " "
		}
		return segment
	})
}

// cleanVideoTitle 清理文件名中的括号标记、年份与画质标签，得到可读片名。
func cleanVideoTitle(base string) string {
	year := extractYear(base)
	cleaned := cleanTitleBrackets(base)
	if year != "" {
		cleaned = strings.Replace(cleaned, year, " ", 1)
	}
	cleaned = strings.NewReplacer("_", " ", ".", " ").Replace(cleaned)
	cleaned = releaseTokenPattern.ReplaceAllString(cleaned, " ")
	cleaned = strings.ReplaceAll(cleaned, "-", " ")
	title := strings.Join(strings.Fields(cleaned), " ")
	if title == "" {
		title = base
	}
	return title
}

// parseVideoFilename 从文件名解析 JAV 番号、片名与年份，并尽量清理画质、编码等发布标记。
func parseVideoFilename(name string) (code, title, year string) {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	year = extractYear(base)
	code, matchedCode := parseJAVCode(base)
	if matchedCode != "" {
		base = strings.Replace(base, matchedCode, " ", 1)
	}
	return code, cleanVideoTitle(base), year
}

// parseEpisodeInfo 从剧集文件名解析剧名与季集号，支持 S01E02、第 2 集、EP02 等常见命名。
func parseEpisodeInfo(name string) (title string, season, episode int, ok bool) {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	cleaned := base
	if match := seasonEpisodePattern.FindStringSubmatchIndex(base); match != nil {
		season, _ = strconv.Atoi(base[match[2]:match[3]])
		episode, _ = strconv.Atoi(base[match[4]:match[5]])
		cleaned = base[:match[0]] + " " + base[match[1]:]
		ok = true
	} else if match := cnEpisodePattern.FindStringSubmatchIndex(base); match != nil {
		episode, _ = strconv.Atoi(base[match[2]:match[3]])
		cleaned = base[:match[0]] + " " + base[match[1]:]
		ok = true
	} else if match := episodeOnlyPattern.FindStringSubmatchIndex(base); match != nil {
		episode, _ = strconv.Atoi(base[match[2]:match[3]])
		cleaned = base[:match[0]] + " " + base[match[1]:]
		ok = true
	}
	if !ok {
		return "", 0, 0, false
	}
	// 文件名可能同时包含多种季集标记（如「S01E01 第 1 集」），统一清理后剩余部分才是剧名。
	cleaned = seasonEpisodePattern.ReplaceAllString(cleaned, " ")
	cleaned = cnEpisodePattern.ReplaceAllString(cleaned, " ")
	cleaned = episodeOnlyPattern.ReplaceAllString(cleaned, " ")
	if season <= 0 {
		season = 1
	}
	return strings.TrimSpace(cleanVideoTitle(cleaned)), season, episode, true
}

// parseSeasonDir 解析季目录名，支持 Season 1、S01、第 1 季，无法识别时返回 0。
func parseSeasonDir(name string) int {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return 0
	}
	match := seasonDirPattern.FindStringSubmatch(trimmed)
	if len(match) == 0 {
		return 0
	}
	for index := 1; index < len(match); index++ {
		if match[index] == "" {
			continue
		}
		if number, err := strconv.Atoi(match[index]); err == nil {
			return number
		}
	}
	// Specials 等特殊季统一归到第 1 季。
	return 1
}

// parseSeriesDir 从剧集目录名解析剧名与年份，如「庆余年 (2019)」→ 庆余年 / 2019。
func parseSeriesDir(name string) (title, year string) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", ""
	}
	year = extractYear(trimmed)
	cleaned := cleanTitleBrackets(trimmed)
	if year != "" {
		cleaned = strings.Replace(cleaned, year, " ", 1)
	}
	cleaned = strings.NewReplacer("_", " ", ".", " ").Replace(cleaned)
	return strings.TrimSpace(strings.Join(strings.Fields(cleaned), " ")), year
}

// parseEpisodePath 按「剧集目录 / 季目录 / 单集文件」的目录层级解析电视剧文件，
// 例如 庆余年 (2019)/Season 1/庆余年 - S01E01 - 第 1 集.strm → 庆余年 / 2019 / 第 1 季 / 第 1 集。
func parseEpisodePath(relPath string) (seriesTitle, year string, season, episode int, episodeTitle string, ok bool) {
	clean := strings.ReplaceAll(strings.TrimSpace(relPath), "\\", "/")
	parts := make([]string, 0, 4)
	for _, part := range strings.Split(clean, "/") {
		if value := strings.TrimSpace(part); value != "" {
			parts = append(parts, value)
		}
	}
	if len(parts) < 2 {
		return "", "", 0, 0, "", false
	}
	fileName := parts[len(parts)-1]
	dirs := parts[:len(parts)-1]
	base := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	episodeTitle = strings.TrimSpace(base)
	fileTitle, fileSeason, fileEpisode, fileOK := parseEpisodeInfo(fileName)
	if len(dirs) >= 2 {
		seriesTitle, year = parseSeriesDir(dirs[0])
		season = parseSeasonDir(dirs[1])
	} else if number := parseSeasonDir(dirs[0]); number > 0 {
		// 只有季目录时，剧名需要从文件名解析。
		seriesTitle = fileTitle
		season = number
	} else {
		seriesTitle, year = parseSeriesDir(dirs[0])
	}
	if season <= 0 {
		if fileOK && fileSeason > 0 {
			season = fileSeason
		} else {
			season = 1
		}
	}
	if fileOK {
		episode = fileEpisode
	}
	if strings.TrimSpace(seriesTitle) == "" {
		return "", "", 0, 0, "", false
	}
	return seriesTitle, year, season, episode, episodeTitle, true
}

// tvRelativePath 返回文件相对媒体库根目录的路径，用于按目录层级解析剧集与季。
func tvRelativePath(rootPath, filePath string) string {
	clean := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/"), "/")
	root := strings.Trim(strings.ReplaceAll(strings.TrimSpace(rootPath), "\\", "/"), "/")
	if root == "" {
		return clean
	}
	if strings.HasPrefix(clean, root+"/") {
		return strings.TrimPrefix(clean, root+"/")
	}
	return clean
}

// shouldProbeSpecs 判断是否需要读取视频元数据：STRM 指向远程地址，
// ffprobe 探测往往超时很久，改为只依赖文件名标记，避免扫描卡住。
func shouldProbeSpecs(name string) bool {
	return !strings.EqualFold(filepath.Ext(name), ".strm")
}

// detectMediaSpecs 从文件名推断分辨率、视频动态范围与音频规格，用于影片筛选。
func detectMediaSpecs(name string) (resolution, videoRange, audioSpec string) {
	switch {
	case uhdPattern.MatchString(name):
		resolution = "4K"
	case fhdPattern.MatchString(name):
		resolution = "1080P"
	case hdPattern.MatchString(name):
		resolution = "720P"
	case sdPattern.MatchString(name):
		resolution = "480P"
	}
	switch {
	case dolbyVisionPattern.MatchString(name):
		videoRange = "杜比视界"
	case hdr10PlusPattern.MatchString(name):
		videoRange = "HDR10+"
	case hdrPattern.MatchString(name):
		videoRange = "HDR10"
	default:
		videoRange = "SDR"
	}
	switch {
	case atmosPattern.MatchString(name):
		audioSpec = "杜比全景声"
	case truehdPattern.MatchString(name):
		audioSpec = "TrueHD"
	case dtsHDPattern.MatchString(name):
		audioSpec = "DTS-HD"
	case dtsPattern.MatchString(name):
		audioSpec = "DTS"
	case ddpPattern.MatchString(name):
		audioSpec = "DDP"
	case ac3Pattern.MatchString(name):
		audioSpec = "AC3"
	case aacPattern.MatchString(name):
		audioSpec = "AAC"
	}
	return resolution, videoRange, audioSpec
}

// backfillMediaSpecs 为历史影片补充画质信息：优先读取视频元数据，失败时回退到文件名标记。
// 该任务在后台执行且每部影片成功后不再重复探测，避免阻塞服务启动。
func (s *Server) backfillMediaSpecs() {
	var movies []model.Movie
	if err := s.db.Where("file_path <> '' AND specs_probed = ?", false).Find(&movies).Error; err != nil {
		return
	}
	ctx := context.Background()
	adapters := map[uint]providers.StorageAdapter{}
	for i := range movies {
		adapter, cached := adapters[movies[i].LibraryID]
		if !cached {
			var library model.Library
			if err := s.db.First(&library, movies[i].LibraryID).Error; err == nil {
				adapter, _ = s.loadAdapterForLibrary(&library)
			}
			adapters[movies[i].LibraryID] = adapter
		}
		if !shouldProbeSpecs(filepath.Base(movies[i].FilePath)) {
			continue
		}
		specs := s.resolveMediaSpecs(ctx, adapter, movies[i].FilePath, filepath.Base(movies[i].FilePath))
		updates := specsUpdates(movies[i], specs)
		if len(updates) > 0 {
			s.db.Model(&model.Movie{}).Where("id = ?", movies[i].ID).Updates(updates)
		}
	}
}

func (s *Server) runLibraryScan(ctx context.Context, libraryID uint) error {
	status := scanStatusPayload{
		Status:    "running",
		Message:   "正在扫描媒体库文件...",
		StartedAt: time.Now().Format(time.RFC3339),
	}
	finishFailed := func(err error) error {
		status.Status = "failed"
		status.Message = err.Error()
		status.FinishedAt = time.Now().Format(time.RFC3339)
		s.saveScanStatus(libraryID, status)
		return err
	}
	var library model.Library
	if err := s.db.First(&library, libraryID).Error; err != nil {
		return finishFailed(fmt.Errorf("媒体库不存在: %w", err))
	}
	adapter, err := s.loadAdapterForLibrary(&library)
	if err != nil {
		return finishFailed(err)
	}
	s.saveScanStatus(libraryID, status)

	var files []providers.StorageEntry
	// listFailed 记录子目录读取是否出现过失败，存在失败时不能认定其余文件已被删除。
	listFailed := false
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, err := adapter.List(ctx, dir)
		if err != nil {
			if depth == 0 {
				return err
			}
			listFailed = true
			return nil
		}
		for _, entry := range entries {
			if entry.IsDir {
				if depth < 6 {
					if err := walk(entry.Path, depth+1); err != nil {
						return err
					}
				}
				continue
			}
			if isVideoFile(entry.Name) {
				files = append(files, entry)
			}
		}
		return nil
	}
	if err := walk(library.RootPath, 0); err != nil {
		return finishFailed(fmt.Errorf("扫描目录失败: %w", err))
	}
	// 已被用户从媒体库移除但保留在存储中的文件不再导入。
	excluded := map[string]bool{}
	var removedFiles []model.RemovedFile
	s.db.Where("library_id = ?", libraryID).Find(&removedFiles)
	for _, removed := range removedFiles {
		excluded[removed.FilePath] = true
	}
	scanned := make(map[string]bool, len(files))
	for _, file := range files {
		scanned[file.Path] = true
	}
	// 文件已不在扫描结果中的影片，可能被移动或重命名，匹配到新文件时复用原记录；
	// 未匹配到新文件的将被视为原视频已删除并清理。未关联文件的影片不参与判定。
	var libraryMovies []model.Movie
	s.db.Where("library_id = ?", libraryID).Find(&libraryMovies)
	missing := make([]*model.Movie, 0, len(libraryMovies))
	for i := range libraryMovies {
		if strings.TrimSpace(libraryMovies[i].FilePath) == "" {
			continue
		}
		if !scanned[libraryMovies[i].FilePath] {
			missing = append(missing, &libraryMovies[i])
		}
	}
	consumed := map[*model.Movie]bool{}
	// pendingScrapes 收集需要刮削的单集，扫描结束后再批量入队，
	// 这样任务列表一开始就能拿到该剧集的总集数。
	var pendingScrapes []pendingEpisodeScrape
	// matchMovedMovie 按“同名同大小 → 同番号同大小 → 同大小且候选唯一”的顺序识别移动/重命名的同一文件。
	matchMovedMovie := func(name string, size int64) *model.Movie {
		if size <= 0 {
			return nil
		}
		for _, movie := range missing {
			if consumed[movie] {
				continue
			}
			if movie.FileSize == size && strings.EqualFold(filepath.Base(movie.FilePath), name) {
				return movie
			}
		}
		if code, _, _ := parseVideoFilename(name); code != "" {
			for _, movie := range missing {
				if consumed[movie] {
					continue
				}
				if movie.FileSize == size && strings.EqualFold(movie.Code, code) {
					return movie
				}
			}
		}
		var unique *model.Movie
		matched := 0
		for _, movie := range missing {
			if consumed[movie] {
				continue
			}
			if movie.FileSize == size {
				unique = movie
				matched++
			}
		}
		if matched == 1 {
			return unique
		}
		return nil
	}
	status.Total = len(files)
	removed := 0
	// 电视剧媒体库按目录层级快速建立条目；影片库保持原有导入逻辑。
	isTVLibrary := strings.EqualFold(strings.TrimSpace(library.MediaType), "tv")
	// queuedSeries 记录本轮已提交刮削任务的剧集，剧集元数据先于单集任务执行。
	queuedSeries := map[uint]bool{}
	queueSeriesScrape := func(target *model.Series) {
		if target == nil || strings.TrimSpace(target.ScrapeSourceID) != "" || queuedSeries[target.ID] {
			return
		}
		queuedSeries[target.ID] = true
		if _, err := s.queue.Enqueue(ctx, "series:scrape", map[string]uint{"series_id": target.ID}); err != nil {
			log.Printf("[atana] 提交剧集刮削任务失败(剧集 %d): %v", target.ID, err)
		}
	}
	processed := 0
	for _, file := range files {
		if excluded[file.Path] {
			status.Skipped++
			continue
		}
		processed++
		// 文件较多时定期刷新进度提示，避免界面长时间停留在初始文案。
		if isTVLibrary && len(files) > 20 && processed%20 == 0 {
			status.Message = fmt.Sprintf("正在扫描媒体库文件… (%d/%d)", processed, status.Total)
			s.saveScanStatus(libraryID, status)
		}
		// 电视剧库按「剧集目录 / 季目录 / 单集文件」解析，解析失败时回退到文件名。
		seriesTitle, seriesYear, tvSeason, tvEpisode, tvEpisodeTitle, tvOK := "", "", 0, 0, "", false
		if isTVLibrary {
			seriesTitle, seriesYear, tvSeason, tvEpisode, tvEpisodeTitle, tvOK = parseEpisodePath(tvRelativePath(library.RootPath, file.Path))
		}
		var existing model.Movie
		err := s.db.Where("library_id = ? AND file_path = ?", libraryID, file.Path).First(&existing).Error
		if err == nil {
			updates := map[string]any{}
			if existing.FileSize != file.Size {
				updates["file_size"] = file.Size
			}
			if isTVLibrary {
				// 电视剧库不做 ffprobe 探测，画质信息仅取文件名标记，避免远程 STRM 拖慢扫描。
				if existing.Resolution == "" || existing.VideoRange == "" || existing.AudioSpec == "" {
					resolution, videoRange, audioSpec := detectMediaSpecs(file.Name)
					for key, value := range specsUpdates(existing, mediaSpecs{Resolution: resolution, VideoRange: videoRange, AudioSpec: audioSpec}) {
						updates[key] = value
					}
				}
			} else if shouldProbeSpecs(file.Name) && (existing.Resolution == "" || existing.VideoRange == "" || existing.AudioSpec == "" || !existing.SpecsProbed) {
				specs := s.resolveMediaSpecs(ctx, adapter, file.Path, file.Name)
				for key, value := range specsUpdates(existing, specs) {
					updates[key] = value
				}
			} else if existing.Resolution == "" || existing.VideoRange == "" || existing.AudioSpec == "" {
				// STRM 等远程文件不读取元数据，仅按文件名标记补充画质。
				resolution, videoRange, audioSpec := detectMediaSpecs(file.Name)
				for key, value := range specsUpdates(existing, mediaSpecs{Resolution: resolution, VideoRange: videoRange, AudioSpec: audioSpec}) {
					updates[key] = value
				}
			}
			// 电视剧库中按影片导入的历史记录转换为单集，并清空旧刮削信息重新刮削。
			if isTVLibrary && existing.MediaType != "tv" {
				updates["media_type"] = "tv"
				updates["scrape_source"] = ""
				updates["scrape_source_id"] = ""
				updates["scrape_source_url"] = ""
				series := strings.TrimSpace(existing.Title)
				season := tvSeason
				episode := existing.EpisodeNumber
				if tvOK {
					series = seriesTitle
					episode = tvEpisode
					updates["title"] = seriesTitle
					updates["season_number"] = tvSeason
					updates["episode_number"] = tvEpisode
					if tvEpisodeTitle != "" {
						updates["episode_title"] = tvEpisodeTitle
					}
				}
				seriesID := uint(0)
				if series != "" {
					target, seriesErr := s.ensureSeriesForEpisode(libraryID, series, seriesYear, season)
					if seriesErr != nil {
						log.Printf("[atana] 创建剧集记录失败「%s」: %v", series, seriesErr)
					} else if target != nil {
						seriesID = target.ID
						updates["series_id"] = target.ID
						queueSeriesScrape(target)
					}
				}
				pendingScrapes = append(pendingScrapes, pendingEpisodeScrape{
					MovieID:  existing.ID,
					SeriesID: seriesID,
					Title:    series,
					Season:   season,
					Episode:  episode,
				})
			}
			if len(updates) > 0 {
				s.db.Model(&existing).Updates(updates)
				status.Updated++
			} else {
				status.Skipped++
			}
			continue
		}
		// 移动或重命名后的文件直接指向原影片记录，避免重复入库。
		if moved := matchMovedMovie(file.Name, file.Size); moved != nil {
			moved.FilePath = file.Path
			moved.FileSize = file.Size
			needsScrape := false
			if isTVLibrary && moved.MediaType != "tv" {
				moved.MediaType = "tv"
				moved.ScrapeSource = ""
				moved.ScrapeSourceID = ""
				moved.ScrapeSourceURL = ""
				if tvOK {
					moved.Title = seriesTitle
					moved.SeasonNumber, moved.EpisodeNumber = tvSeason, tvEpisode
					moved.EpisodeTitle = tvEpisodeTitle
				} else if title, season, episode, ok := parseEpisodeInfo(file.Name); ok {
					moved.SeasonNumber, moved.EpisodeNumber = season, episode
					if strings.TrimSpace(title) != "" {
						moved.Title = strings.TrimSpace(title)
					}
				}
				if target, seriesErr := s.ensureSeriesForEpisode(libraryID, moved.Title, seriesYear, moved.SeasonNumber); seriesErr == nil && target != nil {
					moved.SeriesID = target.ID
					queueSeriesScrape(target)
				}
				needsScrape = true
			}
			// 文件名可能随移动改变，同时借机按新文件补充画质信息。
			if isTVLibrary {
				if moved.Resolution == "" || moved.VideoRange == "" || moved.AudioSpec == "" {
					resolution, videoRange, audioSpec := detectMediaSpecs(file.Name)
					if moved.Resolution == "" {
						moved.Resolution = resolution
					}
					if moved.VideoRange == "" {
						moved.VideoRange = videoRange
					}
					if moved.AudioSpec == "" {
						moved.AudioSpec = audioSpec
					}
				}
			} else if !shouldProbeSpecs(file.Name) {
				// STRM 等远程文件不读取元数据，仅按文件名标记补充画质。
				resolution, videoRange, audioSpec := detectMediaSpecs(file.Name)
				if moved.Resolution == "" {
					moved.Resolution = resolution
				}
				if moved.VideoRange == "" {
					moved.VideoRange = videoRange
				}
				if moved.AudioSpec == "" {
					moved.AudioSpec = audioSpec
				}
			} else if moved.Resolution == "" || moved.VideoRange == "" || moved.AudioSpec == "" || !moved.SpecsProbed {
				specs := s.resolveMediaSpecs(ctx, adapter, file.Path, file.Name)
				if specs.Probed {
					moved.SpecsProbed = true
					if specs.Resolution != "" {
						moved.Resolution = specs.Resolution
					}
					if specs.VideoRange != "" {
						moved.VideoRange = specs.VideoRange
					}
					if specs.AudioSpec != "" {
						moved.AudioSpec = specs.AudioSpec
					}
				} else {
					if moved.Resolution == "" {
						moved.Resolution = specs.Resolution
					}
					if moved.VideoRange == "" {
						moved.VideoRange = specs.VideoRange
					}
					if moved.AudioSpec == "" {
						moved.AudioSpec = specs.AudioSpec
					}
				}
			}
			if err := s.db.Save(moved).Error; err == nil {
				consumed[moved] = true
				status.Updated++
				if needsScrape {
					pendingScrapes = append(pendingScrapes, pendingEpisodeScrape{
						MovieID:  moved.ID,
						SeriesID: moved.SeriesID,
						Title:    moved.Title,
						Season:   moved.SeasonNumber,
						Episode:  moved.EpisodeNumber,
					})
				}
				continue
			}
		}
		code, title, _ := parseVideoFilename(file.Name)
		mediaType := "movie"
		seriesID := uint(0)
		season, episode := 0, 0
		episodeTitle := ""
		resolution, videoRange, audioSpec := "", "", ""
		specsProbed := false
		if isTVLibrary {
			mediaType = "tv"
			if tvOK {
				title = seriesTitle
				season, episode = tvSeason, tvEpisode
				episodeTitle = tvEpisodeTitle
			} else if parsedTitle, parsedSeason, parsedEpisode, ok := parseEpisodeInfo(file.Name); ok {
				if parsedTitle != "" {
					title = parsedTitle
				}
				season, episode = parsedSeason, parsedEpisode
				episodeTitle = strings.TrimSpace(strings.TrimSuffix(file.Name, filepath.Ext(file.Name)))
			}
			// 电视剧库先按文件名标记补充画质，ffprobe 探测留给后台，避免扫描长时间卡住。
			resolution, videoRange, audioSpec = detectMediaSpecs(file.Name)
			// 先按剧名建立剧集记录，刮削失败时单集仍可在剧集页归类展示。
			if target, seriesErr := s.ensureSeriesForEpisode(libraryID, title, seriesYear, season); seriesErr != nil {
				log.Printf("[atana] 创建剧集记录失败「%s」: %v", title, seriesErr)
			} else if target != nil {
				seriesID = target.ID
				queueSeriesScrape(target)
			}
		} else if shouldProbeSpecs(file.Name) {
			specs := s.resolveMediaSpecs(ctx, adapter, file.Path, file.Name)
			resolution, videoRange, audioSpec = specs.Resolution, specs.VideoRange, specs.AudioSpec
			specsProbed = specs.Probed
		} else {
			// STRM 等远程文件不读取元数据，仅按文件名标记补充画质。
			resolution, videoRange, audioSpec = detectMediaSpecs(file.Name)
		}
		movie := model.Movie{
			LibraryID:     libraryID,
			Title:         title,
			Code:          code,
			MediaType:     mediaType,
			SeriesID:      seriesID,
			SeasonNumber:  season,
			EpisodeNumber: episode,
			EpisodeTitle:  episodeTitle,
			FilePath:      file.Path,
			FileSize:      file.Size,
			Resolution:    resolution,
			VideoRange:    videoRange,
			AudioSpec:     audioSpec,
			SpecsProbed:   specsProbed,
		}
		if err := s.db.Create(&movie).Error; err == nil {
			status.Imported++
			if isTVLibrary {
				// 单集刮削任务等扫描完成后统一入队，任务列表可先拿到剧集总集数。
				pendingScrapes = append(pendingScrapes, pendingEpisodeScrape{
					MovieID:  movie.ID,
					SeriesID: movie.SeriesID,
					Title:    movie.Title,
					Season:   movie.SeasonNumber,
					Episode:  movie.EpisodeNumber,
				})
			} else if _, err := s.queue.Enqueue(ctx, "movie:scrape", map[string]uint{"movie_id": movie.ID}); err != nil {
				// 新入库影片异步执行自动刮削，避免阻塞媒体库扫描。
				log.Printf("[atana] 提交自动刮削任务失败(影片 %d): %v", movie.ID, err)
			}
		}
	}
	// 扫描已结束，剧集总集数确定，随后批量提交单集刮削任务。
	s.enqueueEpisodeScrapes(ctx, pendingScrapes)
	// 原视频文件已被删除且未匹配到移动后文件的影片，同步删除影片条目。
	// 扫描期间存在目录读取失败时跳过清理，避免把暂时无法读取的文件误判为已删除。
	if !listFailed {
		for _, movie := range missing {
			if consumed[movie] {
				continue
			}
			s.deleteMovieRecords(movie)
			removed++
		}
		if isTVLibrary {
			s.pruneEmptySeries(libraryID)
		}
	}
	status.Removed = removed
	status.Status = "done"
	status.Message = fmt.Sprintf("扫描完成：发现 %d 个视频，新增 %d，更新 %d，跳过 %d，移除 %d", status.Total, status.Imported, status.Updated, status.Skipped, status.Removed)
	status.FinishedAt = time.Now().Format(time.RFC3339)
	s.saveScanStatus(libraryID, status)
	return nil
}

// pendingEpisodeScrape 记录扫描完成后待提交刮削的单集及其剧集归属信息。
type pendingEpisodeScrape struct {
	MovieID  uint
	SeriesID uint
	Title    string
	Season   int
	Episode  int
}

// enqueueEpisodeScrapes 在扫描结束后批量提交单集刮削任务，
// 并提前预留任务记录，使任务列表能一次显示剧集总集数。
func (s *Server) enqueueEpisodeScrapes(ctx context.Context, items []pendingEpisodeScrape) {
	for _, item := range items {
		id, err := s.queue.Enqueue(ctx, "movie:scrape", map[string]uint{"movie_id": item.MovieID})
		if err != nil {
			log.Printf("[atana] 提交自动刮削任务失败(单集 %d): %v", item.MovieID, err)
			continue
		}
		movie := model.Movie{
			Title:         item.Title,
			SeriesID:      item.SeriesID,
			SeasonNumber:  item.Season,
			EpisodeNumber: item.Episode,
		}
		s.reserveEpisodeScrape(id, &movie)
	}
}
