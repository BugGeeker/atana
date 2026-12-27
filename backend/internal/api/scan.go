package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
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
	bracketPattern      = regexp.MustCompile(`[\[\(【（][^\]\)】）]*[\]\)】）]`)
	releaseTokenPattern = regexp.MustCompile(`(?i)\b(2160p|1080p|720p|480p|4k|8k|uhd|hdr10|hdr|bluray|blu-ray|web-dl|webrip|hdrip|dvdrip|bdrip|remux|x264|x265|h264|h265|hevc|avc|aac|ac3|dts|dts-hd|truehd|atmos|10bit|8bit)\b`)
	yearBracketPattern  = regexp.MustCompile(`[\[\(【（]\s*((?:19|20)\d{2})\s*[\]\)】）]`)
	yearPattern         = regexp.MustCompile(`(?:19|20)\d{2}`)
	// 仅识别 JAV 影片的番号（如 SSIS-123、FC2-PPV-1234567、259LUXU-1234），普通电影/剧集不生成 code。
	fc2CodePattern        = regexp.MustCompile(`(?i)\bFC2[-_ ]?PPV[-_ ]?(\d{5,8})\b`)
	javCodePattern        = regexp.MustCompile(`(?i)\b([a-z]{2,6})[-_](\d{3,5})\b`)
	numericJavCodePattern = regexp.MustCompile(`(?i)\b(\d{3})([a-z]{2,6})[-_](\d{3,5})\b`)
	compactJavCodePattern = regexp.MustCompile(`(?i)^([a-z]{2,6})(\d{3,5})$`)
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

// StartWorkers 注册并启动异步任务消费者（媒体库扫描等）。
func (s *Server) StartWorkers() error {
	return s.queue.Start(func(ctx context.Context, task queue.Task) error {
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
		}
		return nil
	})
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

// parseVideoFilename 从文件名解析 JAV 番号、片名与年份，并尽量清理画质、编码等发布标记。
func parseVideoFilename(name string) (code, title, year string) {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	year = extractYear(base)
	code, matchedCode := parseJAVCode(base)
	cleaned := bracketPattern.ReplaceAllString(base, " ")
	if matchedCode != "" {
		cleaned = strings.Replace(cleaned, matchedCode, " ", 1)
	}
	if year != "" {
		cleaned = strings.Replace(cleaned, year, " ", 1)
	}
	cleaned = strings.NewReplacer("_", " ", ".", " ").Replace(cleaned)
	cleaned = releaseTokenPattern.ReplaceAllString(cleaned, " ")
	cleaned = strings.ReplaceAll(cleaned, "-", " ")
	title = strings.Join(strings.Fields(cleaned), " ")
	if title == "" {
		title = base
	}
	return code, title, year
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
	status.Total = len(files)
	for _, file := range files {
		var existing model.Movie
		err := s.db.Where("library_id = ? AND file_path = ?", libraryID, file.Path).First(&existing).Error
		if err == nil {
			if existing.FileSize != file.Size {
				existing.FileSize = file.Size
				s.db.Save(&existing)
				status.Updated++
			} else {
				status.Skipped++
			}
			continue
		}
		code, title, _ := parseVideoFilename(file.Name)
		movie := model.Movie{
			LibraryID: libraryID,
			Title:     title,
			Code:      code,
			FilePath:  file.Path,
			FileSize:  file.Size,
		}
		if err := s.db.Create(&movie).Error; err == nil {
			status.Imported++
			// 新入库影片异步执行自动刮削，避免阻塞媒体库扫描。
			if _, err := s.queue.Enqueue(ctx, "movie:scrape", map[string]uint{"movie_id": movie.ID}); err != nil {
				log.Printf("[atana] 提交自动刮削任务失败(影片 %d): %v", movie.ID, err)
			}
		}
	}
	status.Status = "done"
	status.Message = fmt.Sprintf("扫描完成：发现 %d 个视频，新增 %d，更新 %d，跳过 %d", status.Total, status.Imported, status.Updated, status.Skipped)
	status.FinishedAt = time.Now().Format(time.RFC3339)
	s.saveScanStatus(libraryID, status)
	return nil
}
