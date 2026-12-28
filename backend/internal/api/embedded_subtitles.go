package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"atana/internal/model"
	"atana/internal/providers"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

type embeddedSubtitleStream struct {
	Index       int               `json:"index"`
	CodecName   string            `json:"codec_name"`
	Tags        map[string]string `json:"tags"`
	Disposition struct {
		Default int `json:"default"`
	} `json:"disposition"`
}

type embeddedSubtitleProbeResult struct {
	Streams []embeddedSubtitleStream `json:"streams"`
}

type embeddedSubtitleDTO struct {
	Index    int    `json:"index"`
	Title    string `json:"title"`
	Language string `json:"language"`
}

type audioStreamDTO struct {
	Index     int    `json:"index"`
	Title     string `json:"title"`
	Language  string `json:"language"`
	Codec     string `json:"codec"`
	IsDefault bool   `json:"is_default"`
}

func textSubtitleCodec(codec string) bool {
	switch strings.ToLower(codec) {
	case "subrip", "srt", "ass", "ssa", "webvtt", "mov_text", "text":
		return true
	default:
		return false
	}
}

func (s *Server) embeddedSubtitleTracks(target string) ([]embeddedSubtitleDTO, error) {
	executable, err := s.ffprobeExecutable()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeRemoteTimeout)
	defer cancel()
	args := []string{"-v", "error", "-select_streams", "s", "-show_entries", "stream=index,codec_name:stream_tags=language,title:stream_disposition=default", "-of", "json"}
	if isRemoteMediaURL(target) {
		args = append(args, "-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0", "-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "5")
	}
	args = append(args, target)
	output, err := exec.CommandContext(ctx, executable, args...).Output()
	if err != nil {
		return nil, err
	}
	var result embeddedSubtitleProbeResult
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, err
	}
	tracks := make([]embeddedSubtitleDTO, 0, len(result.Streams))
	for _, stream := range result.Streams {
		if !textSubtitleCodec(stream.CodecName) {
			continue
		}
		language := strings.TrimSpace(stream.Tags["language"])
		title := strings.TrimSpace(stream.Tags["title"])
		if title == "" {
			title = fmt.Sprintf("内嵌字幕 %d", len(tracks)+1)
		}
		tracks = append(tracks, embeddedSubtitleDTO{Index: stream.Index, Title: title, Language: language})
	}
	return tracks, nil
}

func (s *Server) embeddedAudioTracks(target string) ([]audioStreamDTO, error) {
	executable, err := s.ffprobeExecutable()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeRemoteTimeout)
	defer cancel()
	args := []string{"-v", "error", "-select_streams", "a", "-show_entries", "stream=index,codec_name:stream_tags=language,title:stream_disposition=default", "-of", "json"}
	if isRemoteMediaURL(target) {
		args = append(args, "-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0", "-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "5")
	}
	args = append(args, target)
	output, err := exec.CommandContext(ctx, executable, args...).Output()
	if err != nil {
		return nil, err
	}
	var result embeddedSubtitleProbeResult
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, err
	}
	tracks := make([]audioStreamDTO, 0, len(result.Streams))
	for index, stream := range result.Streams {
		language := strings.TrimSpace(stream.Tags["language"])
		title := strings.TrimSpace(stream.Tags["title"])
		if title == "" {
			title = fmt.Sprintf("音轨 %d", index+1)
		}
		tracks = append(tracks, audioStreamDTO{Index: stream.Index, Title: title, Language: language, Codec: stream.CodecName, IsDefault: stream.Disposition.Default == 1})
	}
	return tracks, nil
}

func (s *Server) subtitleSource(movie model.Movie) (string, func(), error) {
	var library model.Library
	if err := s.db.First(&library, movie.LibraryID).Error; err != nil {
		return "", nil, fmt.Errorf("影片所属媒体库不存在")
	}
	var storage model.Storage
	if err := s.db.First(&storage, library.StorageID).Error; err != nil {
		return "", nil, fmt.Errorf("媒体库绑定的存储不存在")
	}
	adapter, err := providers.BuildStorageAdapter(storage)
	if err != nil {
		return "", nil, err
	}
	rel := movie.FilePath
	if isStrmFile(rel) {
		target, readErr := readStrmTarget(context.Background(), adapter, rel)
		if readErr != nil {
			return "", nil, readErr
		}
		if isRemoteMediaURL(target) {
			return target, func() {}, nil
		}
		if isAbsoluteLocalPath(target) {
			if info, statErr := os.Stat(target); statErr == nil && !info.IsDir() {
				return target, func() {}, nil
			}
		}
		resolved, rootRel := resolveStrmStoragePath(rel, target)
		rel = resolved
		if local, ok := adapter.(providers.LocalPathProvider); ok {
			if path, found := local.LocalPath(rel); found {
				return path, func() {}, nil
			}
			if rootRel != "" && rootRel != rel {
				if path, found := local.LocalPath(rootRel); found {
					return path, func() {}, nil
				}
			}
		}
	} else if local, ok := adapter.(providers.LocalPathProvider); ok {
		if path, found := local.LocalPath(rel); found {
			return path, func() {}, nil
		}
	}

	reader, _, err := adapter.Open(context.Background(), rel)
	if err != nil {
		return "", nil, err
	}
	tmpDir := filepath.Join(s.cfg.DataDir, "tmp")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		_ = reader.Close()
		return "", nil, err
	}
	tmp, err := os.CreateTemp(tmpDir, "embedded-subtitle-*"+filepath.Ext(rel))
	if err != nil {
		_ = reader.Close()
		return "", nil, err
	}
	path := tmp.Name()
	_, copyErr := io.Copy(tmp, reader)
	_ = tmp.Close()
	_ = reader.Close()
	if copyErr != nil {
		_ = os.Remove(path)
		return "", nil, copyErr
	}
	return path, func() { _ = os.Remove(path) }, nil
}

func (s *Server) movieForSubtitleRequest(c *app.RequestContext) (model.Movie, bool) {
	id, err := paramID(c)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return model.Movie{}, false
	}
	var movie model.Movie
	if err := s.db.First(&movie, id).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片不存在")
		return model.Movie{}, false
	}
	if !s.movieAccessible(currentUser(c), &movie) {
		fail(c, consts.StatusForbidden, "无权访问该影片")
		return model.Movie{}, false
	}
	return movie, true
}

func (s *Server) listEmbeddedSubtitles(c *app.RequestContext) {
	movie, found := s.movieForSubtitleRequest(c)
	if !found {
		return
	}
	target, cleanup, err := s.subtitleSource(movie)
	if err != nil {
		fail(c, consts.StatusBadGateway, "无法读取影片字幕轨道: "+err.Error())
		return
	}
	defer cleanup()
	tracks, err := s.embeddedSubtitleTracks(target)
	if err != nil {
		fail(c, consts.StatusBadGateway, "读取内嵌字幕失败: "+err.Error())
		return
	}
	ok(c, utils.H{"items": tracks})
}

func (s *Server) listAudioTracks(c *app.RequestContext) {
	movie, found := s.movieForSubtitleRequest(c)
	if !found {
		return
	}
	target, cleanup, err := s.subtitleSource(movie)
	if err != nil {
		fail(c, consts.StatusBadGateway, "无法读取影片音轨: "+err.Error())
		return
	}
	defer cleanup()
	tracks, err := s.embeddedAudioTracks(target)
	if err != nil {
		fail(c, consts.StatusBadGateway, "读取音轨失败: "+err.Error())
		return
	}
	ok(c, utils.H{"items": tracks})
}

func (s *Server) embeddedSubtitleFile(c *app.RequestContext) {
	movie, ok := s.movieForSubtitleRequest(c)
	if !ok {
		return
	}
	index, err := strconv.Atoi(c.Param("index"))
	if err != nil || index < 0 {
		fail(c, consts.StatusBadRequest, "无效的字幕轨道")
		return
	}
	target, cleanup, err := s.subtitleSource(movie)
	if err != nil {
		fail(c, consts.StatusBadGateway, "无法读取影片字幕: "+err.Error())
		return
	}
	defer cleanup()
	tracks, err := s.embeddedSubtitleTracks(target)
	if err != nil {
		fail(c, consts.StatusBadGateway, "读取内嵌字幕失败: "+err.Error())
		return
	}
	found := false
	for _, track := range tracks {
		if track.Index == index {
			found = true
			break
		}
	}
	if !found {
		fail(c, consts.StatusNotFound, "内嵌字幕轨道不存在或格式不支持")
		return
	}
	ffmpeg, err := exec.LookPath(s.cfg.FFmpegPath)
	if err != nil {
		fail(c, consts.StatusNotImplemented, "未检测到 ffmpeg，无法提取内嵌字幕")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	args := []string{"-hide_banner", "-loglevel", "error"}
	if isRemoteMediaURL(target) {
		args = append(args, "-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0", "-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "5")
	}
	args = append(args, "-i", target, "-map", "0:"+strconv.Itoa(index), "-f", "webvtt", "pipe:1")
	output, err := exec.CommandContext(ctx, ffmpeg, args...).Output()
	if err != nil {
		fail(c, consts.StatusBadGateway, "提取内嵌字幕失败: "+err.Error())
		return
	}
	c.Data(consts.StatusOK, "text/vtt; charset=utf-8", output)
}
