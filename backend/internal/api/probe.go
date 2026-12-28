package api

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"atana/internal/model"
	"atana/internal/providers"
)

// mediaSpecs 表示影片的画质信息；Probed 标记这些信息是否已从视频元数据读取成功。
type mediaSpecs struct {
	Resolution string
	VideoRange string
	AudioSpec  string
	Probed     bool
}

type ffprobeSideData struct {
	SideDataType string `json:"side_data_type"`
}

type ffprobeStream struct {
	CodecType     string            `json:"codec_type"`
	CodecName     string            `json:"codec_name"`
	Profile       string            `json:"profile"`
	CodecTag      string            `json:"codec_tag_string"`
	ColorTransfer string            `json:"color_transfer"`
	Width         int               `json:"width"`
	Height        int               `json:"height"`
	SideDataList  []ffprobeSideData `json:"side_data_list"`
	Tags          map[string]string `json:"tags"`
}

type ffprobeFormat struct {
	Duration string `json:"duration"`
}

type ffprobeOutput struct {
	Streams []ffprobeStream `json:"streams"`
	Format  ffprobeFormat   `json:"format"`
}

const (
	probeLocalTimeout  = 20 * time.Second
	probeRemoteTimeout = 60 * time.Second
)

// ffprobeExecutable 依据配置的 ffmpeg 路径推导 ffprobe 可执行文件位置。
func (s *Server) ffprobeExecutable() (string, error) {
	configured := strings.TrimSpace(s.cfg.FFmpegPath)
	if configured == "" {
		configured = "ffmpeg"
	}
	dir, base := filepath.Split(configured)
	if idx := strings.Index(strings.ToLower(base), "ffmpeg"); idx >= 0 {
		name := base[:idx] + "ffprobe" + base[idx+len("ffmpeg"):]
		return exec.LookPath(filepath.Join(dir, name))
	}
	return exec.LookPath("ffprobe")
}

// resolveMediaSpecs 优先使用视频元数据，解析失败时回退到文件名标记。
func (s *Server) resolveMediaSpecs(ctx context.Context, adapter providers.StorageAdapter, filePath, fileName string) mediaSpecs {
	resolution, videoRange, audioSpec := detectMediaSpecs(fileName)
	specs := mediaSpecs{Resolution: resolution, VideoRange: videoRange, AudioSpec: audioSpec}
	if adapter == nil {
		return specs
	}
	target, ok := s.probeTarget(ctx, adapter, filePath)
	if !ok {
		return specs
	}
	probed, ok := s.probeMediaSpecs(ctx, target)
	if !ok {
		return specs
	}
	specs.Probed = true
	if probed.Resolution != "" {
		specs.Resolution = probed.Resolution
	}
	if probed.VideoRange != "" {
		specs.VideoRange = probed.VideoRange
	}
	if probed.AudioSpec != "" {
		specs.AudioSpec = probed.AudioSpec
	}
	return specs
}

// specsUpdates 返回模型需要更新的画质字段：元数据优先覆盖，文件名仅用于填补空缺。
func specsUpdates(current model.Movie, specs mediaSpecs) map[string]any {
	updates := map[string]any{}
	if specs.Probed {
		if specs.Resolution != "" && specs.Resolution != current.Resolution {
			updates["resolution"] = specs.Resolution
		}
		if specs.VideoRange != "" && specs.VideoRange != current.VideoRange {
			updates["video_range"] = specs.VideoRange
		}
		if specs.AudioSpec != "" && specs.AudioSpec != current.AudioSpec {
			updates["audio_spec"] = specs.AudioSpec
		}
		updates["specs_probed"] = true
		return updates
	}
	if current.Resolution == "" && specs.Resolution != "" {
		updates["resolution"] = specs.Resolution
	}
	if current.VideoRange == "" && specs.VideoRange != "" {
		updates["video_range"] = specs.VideoRange
	}
	if current.AudioSpec == "" && specs.AudioSpec != "" {
		updates["audio_spec"] = specs.AudioSpec
	}
	return updates
}

// probeTarget 返回 ffprobe 可直接读取的地址：本地文件路径或 STRM 指向的网络视频地址。
func (s *Server) probeTarget(ctx context.Context, adapter providers.StorageAdapter, filePath string) (string, bool) {
	if isStrmFile(filePath) {
		target, err := readStrmTarget(ctx, adapter, filePath)
		if err != nil {
			return "", false
		}
		if isRemoteMediaURL(target) {
			return target, true
		}
		if isAbsoluteLocalPath(target) {
			if info, statErr := os.Stat(target); statErr == nil && !info.IsDir() {
				return target, true
			}
			return "", false
		}
		rel, rootRel := resolveStrmStoragePath(filePath, target)
		if local, okLocal := adapter.(providers.LocalPathProvider); okLocal {
			if fullPath, okPath := local.LocalPath(rel); okPath {
				return fullPath, true
			}
			if rootRel != "" && rootRel != rel {
				if fullPath, okPath := local.LocalPath(rootRel); okPath {
					return fullPath, true
				}
			}
		}
		return "", false
	}
	if local, okLocal := adapter.(providers.LocalPathProvider); okLocal {
		if fullPath, okPath := local.LocalPath(filePath); okPath {
			return fullPath, true
		}
	}
	return "", false
}

// probeMediaSpecs 调用 ffprobe 读取分辨率、动态范围与音频规格；失败时返回 ok=false。
// probeMediaDuration reads the source container duration in seconds. Remote sources
// are probed with the same reconnect and user-agent settings used for media playback.
func (s *Server) probeMovieDuration(parent context.Context, adapter providers.StorageAdapter, filePath string) (int, bool) {
	target, ok := s.probeTarget(parent, adapter, filePath)
	if !ok {
		return 0, false
	}
	return s.probeMediaDuration(parent, target)
}

func (s *Server) probeMediaDuration(parent context.Context, target string) (int, bool) {
	executable, err := s.ffprobeExecutable()
	if err != nil {
		return 0, false
	}
	remote := isRemoteMediaURL(target)
	timeout := probeLocalTimeout
	if remote {
		timeout = probeRemoteTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	args := []string{"-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1"}
	if remote {
		args = append(args,
			"-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0",
			"-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "5",
		)
	}
	args = append(args, target)
	output, err := exec.CommandContext(ctx, executable, args...).Output()
	if err != nil {
		return 0, false
	}
	seconds, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil || seconds <= 0 {
		return 0, false
	}
	return int(seconds + 0.5), true
}

func (s *Server) persistPlaybackResolution(ctx context.Context, movieID uint, target string) {
	if movieID == 0 {
		return
	}
	var movie model.Movie
	if err := s.db.Select("resolution").First(&movie, movieID).Error; err != nil || strings.TrimSpace(movie.Resolution) != "" {
		return
	}
	specs, ok := s.probeMediaSpecs(ctx, target)
	if !ok || strings.TrimSpace(specs.Resolution) == "" {
		return
	}
	_ = s.db.Model(&model.Movie{}).
		Where("id = ? AND (resolution = '' OR resolution IS NULL)", movieID).
		Update("resolution", specs.Resolution).Error
}

func (s *Server) probeMediaSpecs(parent context.Context, target string) (mediaSpecs, bool) {
	executable, err := s.ffprobeExecutable()
	if err != nil {
		return mediaSpecs{}, false
	}
	remote := isRemoteMediaURL(target)
	timeout := probeLocalTimeout
	if remote {
		timeout = probeRemoteTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	args := []string{"-v", "error", "-print_format", "json", "-show_streams"}
	if remote {
		args = append(args,
			"-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0",
			"-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "5",
		)
	}
	args = append(args, target)
	output, err := exec.CommandContext(ctx, executable, args...).Output()
	if err != nil {
		return mediaSpecs{}, false
	}
	var parsed ffprobeOutput
	if err := json.Unmarshal(output, &parsed); err != nil {
		return mediaSpecs{}, false
	}
	specs := mediaSpecs{}
	hasVideo := false
	for _, stream := range parsed.Streams {
		if stream.CodecType != "video" || hasVideo {
			continue
		}
		if stream.Width <= 0 || stream.Height <= 0 {
			continue
		}
		hasVideo = true
		specs.Resolution = resolutionFromDimensions(stream.Width, stream.Height)
		specs.VideoRange = videoRangeFromStream(stream)
	}
	specs.AudioSpec = audioSpecFromStreams(parsed.Streams)
	if !hasVideo && specs.AudioSpec == "" {
		return mediaSpecs{}, false
	}
	return specs, true
}

// resolutionFromDimensions 按画面长边归类分辨率。
func resolutionFromDimensions(width, height int) string {
	longEdge := width
	if height > width {
		longEdge = height
	}
	switch {
	case longEdge >= 3200:
		return "4K"
	case longEdge >= 1600:
		return "1080P"
	case longEdge >= 1050:
		return "720P"
	case longEdge >= 640:
		return "480P"
	default:
		return ""
	}
}

// videoRangeFromStream 依据传输特性与 HDR 元数据判断动态范围。
func videoRangeFromStream(stream ffprobeStream) string {
	dolbyVision := false
	hdr10Plus := false
	for _, sideData := range stream.SideDataList {
		value := strings.ToLower(sideData.SideDataType)
		if strings.Contains(value, "dovi") || strings.Contains(value, "dolby vision") {
			dolbyVision = true
		}
		if strings.Contains(value, "hdr10+") || strings.Contains(value, "hdr10 plus") {
			hdr10Plus = true
		}
	}
	tag := strings.ToLower(stream.CodecTag)
	if strings.Contains(tag, "dvh") || strings.Contains(tag, "dovi") {
		dolbyVision = true
	}
	hdr := false
	switch strings.ToLower(stream.ColorTransfer) {
	case "smpte2084", "smpte428", "arib-std-b67":
		hdr = true
	}
	switch {
	case dolbyVision:
		return "杜比视界"
	case hdr10Plus:
		return "HDR10+"
	case hdr:
		return "HDR10"
	default:
		return "SDR"
	}
}

// audioSpecFromStreams 在多音轨中选取规格最高的一条作为音频规格。
func audioSpecFromStreams(streams []ffprobeStream) string {
	best := ""
	bestRank := 0
	for _, stream := range streams {
		spec, rank := audioSpecFromStream(stream)
		if rank > bestRank {
			best, bestRank = spec, rank
		}
	}
	return best
}

func audioSpecFromStream(stream ffprobeStream) (string, int) {
	if stream.CodecType != "audio" {
		return "", 0
	}
	codec := strings.ToLower(stream.CodecName)
	profile := strings.ToLower(stream.Profile)
	tag := strings.ToLower(stream.CodecTag)
	title := ""
	for key, value := range stream.Tags {
		if strings.EqualFold(key, "title") {
			title = strings.ToLower(value)
		}
	}
	if strings.Contains(profile, "atmos") || strings.Contains(tag, "atmos") || strings.Contains(title, "atmos") {
		return "杜比全景声", 7
	}
	switch codec {
	case "truehd":
		return "TrueHD", 6
	case "dts":
		if strings.Contains(profile, "hd") || strings.Contains(profile, "ma") {
			return "DTS-HD", 5
		}
		return "DTS", 4
	case "eac3":
		return "DDP", 3
	case "ac3":
		return "AC3", 2
	case "aac":
		return "AAC", 1
	}
	return "", 0
}
