package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"atana/internal/model"
	"atana/internal/providers"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

var windowsAbsPathPattern = regexp.MustCompile(`^[A-Za-z]:[\\/]`)

var remoteMediaClient = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	},
}

func isStrmFile(filePath string) bool {
	return strings.EqualFold(filepath.Ext(filePath), ".strm")
}

func readStrmTarget(ctx context.Context, adapter providers.StorageAdapter, filePath string) (string, error) {
	reader, _, err := adapter.Open(ctx, filePath)
	if err != nil {
		return "", fmt.Errorf("无法读取 STRM 文件: %w", err)
	}
	defer reader.Close()
	raw, err := io.ReadAll(io.LimitReader(reader, 16*1024))
	if err != nil {
		return "", fmt.Errorf("读取 STRM 文件失败: %w", err)
	}
	text := strings.TrimPrefix(string(raw), "\uFEFF")
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" {
			continue
		}
		if len(line) >= 2 && strings.HasPrefix(line, "\"") && strings.HasSuffix(line, "\"") {
			line = strings.TrimSpace(strings.Trim(line, "\""))
		}
		if line != "" {
			return line, nil
		}
	}
	return "", errors.New("STRM 文件内容为空")
}

func isRemoteMediaURL(target string) bool {
	parsed, err := url.Parse(target)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	return (scheme == "http" || scheme == "https") && parsed.Host != ""
}

func remoteRequest(ctx context.Context, target, rangeHeader string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0")
	req.Header.Set("Accept", "*/*")
	// 禁用自动压缩，保证 Range 字节范围与远端一致。
	req.Header.Set("Accept-Encoding", "identity")
	if rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}
	return remoteMediaClient.Do(req)
}

func remoteURLMediaName(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	base := path.Base(parsed.Path)
	if base == "." || base == "/" || base == "" {
		return ""
	}
	return base
}

// streamContentType 优先使用远端返回的媒体类型，缺失或为通用二进制流时按地址后缀推断。
func streamContentType(headerValue, mediaName string) string {
	ct := strings.TrimSpace(strings.Split(headerValue, ";")[0])
	lower := strings.ToLower(ct)
	if strings.HasPrefix(lower, "video/") || lower == "application/vnd.apple.mpegurl" || lower == "application/x-mpegurl" || lower == "application/dash+xml" {
		return headerValue
	}
	if mediaName != "" {
		if derived := videoContentType(mediaName); derived != "application/octet-stream" {
			return derived
		}
	}
	if ct != "" {
		return headerValue
	}
	return "application/octet-stream"
}

func isAbsoluteLocalPath(target string) bool {
	return filepath.IsAbs(target) || windowsAbsPathPattern.MatchString(target) || strings.HasPrefix(target, `\\`)
}

// resolveStrmStoragePath 返回 STRM 目标的存储内相对路径，以及必要时按存储根目录解析的回退路径。
func resolveStrmStoragePath(strmPath, target string) (rel, rootRel string) {
	normalized := strings.ReplaceAll(strings.TrimSpace(target), "\\", "/")
	if strings.HasPrefix(normalized, "/") {
		rootRel = strings.TrimLeft(normalized, "/")
		return rootRel, ""
	}
	dir := path.Dir(strings.ReplaceAll(strmPath, "\\", "/"))
	rel = path.Join(dir, normalized)
	rootRel = path.Clean(strings.TrimLeft(normalized, "/"))
	if rootRel == "." || rootRel == "/" {
		rootRel = ""
	}
	return rel, rootRel
}

func (s *Server) getStrmTarget(c *app.RequestContext) {
	movie, found := s.movieForSubtitleRequest(c)
	if !found {
		return
	}
	if !isStrmFile(movie.FilePath) {
		fail(c, consts.StatusBadRequest, "该影片不是 STRM 文件")
		return
	}
	var library model.Library
	if err := s.db.First(&library, movie.LibraryID).Error; err != nil {
		fail(c, consts.StatusNotFound, "影片所属媒体库不存在")
		return
	}
	var storage model.Storage
	if err := s.db.First(&storage, library.StorageID).Error; err != nil {
		fail(c, consts.StatusNotFound, "媒体库绑定的存储不存在")
		return
	}
	adapter, err := providers.BuildStorageAdapter(storage)
	if err != nil {
		fail(c, consts.StatusBadRequest, err.Error())
		return
	}
	target, err := readStrmTarget(context.Background(), adapter, movie.FilePath)
	if err != nil {
		fail(c, consts.StatusBadGateway, err.Error())
		return
	}
	if !isRemoteMediaURL(target) {
		fail(c, consts.StatusBadRequest, "STRM 文件未指向 HTTP 或 HTTPS 视频地址")
		return
	}
	ok(c, utils.H{"url": target})
}

func (s *Server) streamStrmMovie(c *app.RequestContext, movie model.Movie, adapter providers.StorageAdapter, transcodeMode bool) {
	target, err := readStrmTarget(context.Background(), adapter, movie.FilePath)
	if err != nil {
		fail(c, consts.StatusNotFound, err.Error())
		return
	}
	if isRemoteMediaURL(target) {
		if transcodeMode {
			s.streamTranscoded(c, target, remoteURLMediaName(target), nil, movie.ID)
			return
		}
		s.proxyRemoteMedia(c, target)
		return
	}
	// 若 STRM 指向本机可直接访问的绝对路径则直接使用；其余按存储内路径解析。
	if isAbsoluteLocalPath(target) {
		if info, statErr := os.Stat(target); statErr == nil && !info.IsDir() {
			if file, openErr := os.Open(target); openErr == nil {
				s.serveMediaReader(c, movie.ID, target, file, info.Size(), target)
				return
			}
		}
	}
	rel, rootRel := resolveStrmStoragePath(movie.FilePath, target)
	reader, size, err := adapter.Open(context.Background(), rel)
	if err != nil && rootRel != "" && rootRel != rel {
		if altReader, altSize, altErr := adapter.Open(context.Background(), rootRel); altErr == nil {
			reader, size, err = altReader, altSize, nil
			rel = rootRel
		}
	}
	if err != nil {
		fail(c, consts.StatusNotFound, "无法打开 STRM 指向的媒体: "+err.Error())
		return
	}
	localPath := ""
	if transcodeMode {
		if local, okLocal := adapter.(providers.LocalPathProvider); okLocal {
			if fullPath, okPath := local.LocalPath(rel); okPath {
				localPath = fullPath
			}
		}
	}
	s.serveMediaReader(c, movie.ID, rel, reader, size, localPath)
}

func (s *Server) proxyRemoteMedia(c *app.RequestContext, target string) {
	resp, err := remoteRequest(context.Background(), target, string(c.GetHeader("Range")))
	if err != nil {
		fail(c, consts.StatusBadGateway, "无法连接远程媒体源: "+err.Error())
		return
	}
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		defer resp.Body.Close()
		if contentRange := resp.Header.Get("Content-Range"); contentRange != "" {
			c.Header("Content-Range", contentRange)
		}
		fail(c, consts.StatusRequestedRangeNotSatisfiable, "远程媒体源拒绝了请求的范围")
		return
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		defer resp.Body.Close()
		fail(c, consts.StatusBadGateway, fmt.Sprintf("远程媒体源返回 HTTP %d", resp.StatusCode))
		return
	}
	finalURL := target
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	c.Header("Content-Type", streamContentType(resp.Header.Get("Content-Type"), remoteURLMediaName(finalURL)))
	c.Header("Cache-Control", "no-store")
	if acceptRanges := resp.Header.Get("Accept-Ranges"); acceptRanges != "" {
		c.Header("Accept-Ranges", acceptRanges)
	} else if resp.StatusCode == http.StatusPartialContent {
		c.Header("Accept-Ranges", "bytes")
	}
	if contentRange := resp.Header.Get("Content-Range"); contentRange != "" {
		c.Header("Content-Range", contentRange)
	}
	size := int64(-1)
	if contentLength := resp.Header.Get("Content-Length"); contentLength != "" {
		c.Header("Content-Length", contentLength)
		if parsed, parseErr := strconv.ParseInt(contentLength, 10, 64); parseErr == nil {
			size = parsed
		}
	}
	c.Status(resp.StatusCode)
	if size >= 0 {
		c.Response.SetBodyStream(&streamingCloser{reader: resp.Body}, int(size))
		return
	}
	c.Response.SetBodyStream(&streamingCloser{reader: resp.Body}, -1)
}
