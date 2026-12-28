package api

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"atana/internal/model"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

type probeDetailStream struct {
	CodecType     string `json:"codec_type"`
	CodecName     string `json:"codec_name"`
	Width         int    `json:"width"`
	Height        int    `json:"height"`
	BitRate       string `json:"bit_rate"`
	AvgFrameRate  string `json:"avg_frame_rate"`
	BitsRawSample string `json:"bits_per_raw_sample"`
	BitsSample    int    `json:"bits_per_sample"`
	PixelFormat   string `json:"pix_fmt"`
	Channels      int    `json:"channels"`
	ChannelLayout string `json:"channel_layout"`
	SampleRate    string `json:"sample_rate"`
}

type probeDetailFormat struct {
	FormatName string `json:"format_name"`
	Size       string `json:"size"`
	BitRate    string `json:"bit_rate"`
	Duration   string `json:"duration"`
}

type probeDetailOutput struct {
	Streams []probeDetailStream `json:"streams"`
	Format  probeDetailFormat   `json:"format"`
}

type playbackInfoDTO struct {
	PlaybackType  string `json:"playback_type"`
	Container     string `json:"container"`
	FileSize      int64  `json:"file_size"`
	Width         int    `json:"width"`
	Height        int    `json:"height"`
	VideoCodec    string `json:"video_codec"`
	VideoRange    string `json:"video_range"`
	VideoBitRate  int64  `json:"video_bitrate"`
	FrameRate     string `json:"frame_rate"`
	BitDepth      int    `json:"bit_depth"`
	PixelFormat   string `json:"pixel_format"`
	AudioCodec    string `json:"audio_codec"`
	AudioChannels int    `json:"audio_channels"`
	AudioBitRate  int64  `json:"audio_bitrate"`
	SampleRate    int64  `json:"sample_rate"`
}

func parseProbeInt(value string) int64 {
	parsed, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	return parsed
}

func parseFrameRate(value string) string {
	parts := strings.SplitN(value, "/", 2)
	if len(parts) != 2 {
		return ""
	}
	numerator, err1 := strconv.ParseFloat(parts[0], 64)
	denominator, err2 := strconv.ParseFloat(parts[1], 64)
	if err1 != nil || err2 != nil || denominator == 0 {
		return ""
	}
	return strconv.FormatFloat(numerator/denominator, 'f', 2, 64)
}

func (s *Server) probePlaybackInfo(target string, movie model.Movie, c *app.RequestContext) playbackInfoDTO {
	info := playbackInfoDTO{
		Width: movie.Width, Height: movie.Height, VideoRange: movie.VideoRange,
		FileSize: movie.FileSize, Container: strings.TrimPrefix(strings.ToUpper(filepath.Ext(movie.FilePath)), "."),
	}
	transcode := strings.EqualFold(c.Query("mode"), "transcode")
	switch {
	case transcode:
		info.PlaybackType = "转码播放"
	case isStrmFile(movie.FilePath):
		info.PlaybackType = "STRM 直连播放"
	default:
		info.PlaybackType = "原视频直连播放"
	}
	executable, err := s.ffprobeExecutable()
	if err != nil {
		return info
	}
	args := []string{"-v", "error", "-show_streams", "-show_format", "-of", "json"}
	if isRemoteMediaURL(target) {
		args = append(args, "-user_agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0", "-reconnect", "1", "-reconnect_streamed", "1", "-reconnect_delay_max", "5")
	}
	args = append(args, target)
	ctx, cancel := context.WithTimeout(context.Background(), probeRemoteTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, executable, args...).Output()
	if err != nil {
		return info
	}
	var result probeDetailOutput
	if json.Unmarshal(output, &result) != nil {
		return info
	}
	info.Container = result.Format.FormatName
	if size := parseProbeInt(result.Format.Size); size > 0 {
		info.FileSize = size
	}
	for _, stream := range result.Streams {
		if stream.CodecType == "video" && info.VideoCodec == "" {
			info.VideoCodec = strings.ToUpper(stream.CodecName)
			if stream.Width > 0 {
				info.Width = stream.Width
			}
			if stream.Height > 0 {
				info.Height = stream.Height
			}
			info.VideoBitRate = parseProbeInt(stream.BitRate)
			info.FrameRate = parseFrameRate(stream.AvgFrameRate)
			info.PixelFormat = stream.PixelFormat
			info.BitDepth, _ = strconv.Atoi(stream.BitsRawSample)
			if info.BitDepth == 0 {
				info.BitDepth = stream.BitsSample
			}
		}
		if stream.CodecType == "audio" && info.AudioCodec == "" {
			info.AudioCodec = strings.ToUpper(stream.CodecName)
			info.AudioChannels = stream.Channels
			info.AudioBitRate = parseProbeInt(stream.BitRate)
			info.SampleRate = parseProbeInt(stream.SampleRate)
		}
	}
	if info.VideoBitRate == 0 {
		info.VideoBitRate = parseProbeInt(result.Format.BitRate)
	}
	return info
}

func (s *Server) getPlaybackInfo(c *app.RequestContext) {
	movie, found := s.movieForSubtitleRequest(c)
	if !found {
		return
	}
	target, cleanup, err := s.subtitleSource(movie)
	if err != nil {
		fail(c, consts.StatusBadGateway, "无法读取媒体信息: "+err.Error())
		return
	}
	defer cleanup()
	info := s.probePlaybackInfo(target, movie, c)
	ok(c, utils.H{"item": info})
}
