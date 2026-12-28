package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"atana/internal/model"

	"github.com/hirochachacha/go-smb2"
)

// StorageEntry 描述存储中的一个文件或目录。
type StorageEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

// StorageAdapter 屏蔽不同存储后端的差异，供媒体库扫描与播放复用。
type StorageAdapter interface {
	Test(ctx context.Context) error
	List(ctx context.Context, dir string) ([]StorageEntry, error)
	Open(ctx context.Context, filePath string) (io.ReadCloser, int64, error)
}

// StorageFileDeleter 由支持删除文件的存储实现，用于“删除影片并删除视频文件”。
type StorageFileDeleter interface {
	Delete(ctx context.Context, filePath string) error
}

// StorageConfigSchema 返回各存储类型所需配置项，供前端动态渲染表单。
func StorageConfigSchema() map[string][]map[string]string {
	return map[string][]map[string]string{
		"local": {
			{"key": "root", "label": "根目录", "placeholder": "如 ./data/media"},
		},
		"smb": {
			{"key": "host", "label": "主机", "placeholder": "192.168.1.10"},
			{"key": "port", "label": "端口", "placeholder": "445"},
			{"key": "share", "label": "共享名", "placeholder": "media"},
			{"key": "root", "label": "共享内根路径", "placeholder": "可选，如 movies"},
			{"key": "username", "label": "用户名", "placeholder": ""},
			{"key": "password", "label": "密码", "placeholder": ""},
			{"key": "domain", "label": "域", "placeholder": "可选"},
		},
		"openlist": {
			{"key": "base_url", "label": "服务地址", "placeholder": "http://127.0.0.1:5244"},
			{"key": "token", "label": "令牌", "placeholder": "OpenList 后台获取"},
			{"key": "root", "label": "根路径", "placeholder": "可选，如 /媒体"},
		},
		"alist": {
			{"key": "base_url", "label": "服务地址", "placeholder": "http://127.0.0.1:5244"},
			{"key": "token", "label": "令牌", "placeholder": "Alist 后台获取"},
			{"key": "root", "label": "根路径", "placeholder": "可选，如 /媒体"},
		},
		"aliyun": {
			{"key": "access_token", "label": "访问令牌", "placeholder": "阿里云盘 OpenAPI access_token"},
			{"key": "drive_id", "label": "网盘 ID", "placeholder": "留空自动获取默认网盘"},
			{"key": "base_url", "label": "接口地址", "placeholder": "https://openapi.alipan.com"},
		},
		"115": {
			{"key": "cookie", "label": "Cookie", "placeholder": "115 网页端 Cookie"},
			{"key": "cid", "label": "根目录 CID", "placeholder": "0"},
			{"key": "base_url", "label": "接口地址", "placeholder": "https://webapi.115.com"},
		},
		"guangya": {
			{"key": "base_url", "label": "接口地址", "placeholder": "https://光鸭云盘开放接口地址"},
			{"key": "token", "label": "访问令牌", "placeholder": ""},
			{"key": "root_id", "label": "根目录 ID", "placeholder": "0"},
		},
	}
}

func BuildStorageAdapter(st model.Storage) (StorageAdapter, error) {
	switch st.Type {
	case "local":
		return newLocalStorage(st), nil
	case "smb":
		return newSMBStorage(st), nil
	case "openlist", "alist":
		return newAListStorage(st), nil
	case "aliyun":
		return newAliyunStorage(st), nil
	case "115":
		return newDrive115Storage(st), nil
	case "guangya":
		return newGuangyaStorage(st), nil
	default:
		return nil, fmt.Errorf("不支持的存储类型: %s", st.Type)
	}
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

// ---------- 本地存储 ----------

type localStorage struct {
	root string
}

func newLocalStorage(st model.Storage) *localStorage {
	root := st.Config["root"]
	if root == "" {
		root = filepath.Join("data", "media")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		abs = root
	}
	return &localStorage{root: abs}
}

func (l *localStorage) resolve(rel string) (string, error) {
	rel = strings.TrimLeft(strings.ReplaceAll(rel, "/", string(filepath.Separator)), string(filepath.Separator))
	full := filepath.Join(l.root, rel)
	root := filepath.Clean(l.root)
	base := root
	if !strings.HasSuffix(base, string(filepath.Separator)) {
		base += string(filepath.Separator)
	}
	if full != root && !strings.HasPrefix(full, base) {
		return "", errors.New("路径超出存储根目录")
	}
	return full, nil
}

func (l *localStorage) Test(_ context.Context) error {
	info, err := os.Stat(l.root)
	if err != nil {
		return fmt.Errorf("无法访问根目录: %w", err)
	}
	if !info.IsDir() {
		return errors.New("配置的根路径不是目录")
	}
	return nil
}

func (l *localStorage) List(_ context.Context, dir string) ([]StorageEntry, error) {
	full, err := l.resolve(dir)
	if err != nil {
		return nil, err
	}
	dirEntries, err := os.ReadDir(full)
	if err != nil {
		return nil, err
	}
	entries := make([]StorageEntry, 0, len(dirEntries))
	for _, entry := range dirEntries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		rel := path.Join(strings.Trim(dir, "/"), entry.Name())
		entries = append(entries, StorageEntry{
			Name:  entry.Name(),
			Path:  rel,
			IsDir: entry.IsDir(),
			Size:  info.Size(),
		})
	}
	return entries, nil
}

// LocalPathProvider 由本地存储实现，便于转码时直接让 ffmpeg 读取真实路径。
type LocalPathProvider interface {
	LocalPath(rel string) (string, bool)
}

func (l *localStorage) LocalPath(rel string) (string, bool) {
	full, err := l.resolve(rel)
	if err != nil {
		return "", false
	}
	return full, true
}

func (l *localStorage) Open(_ context.Context, filePath string) (io.ReadCloser, int64, error) {
	full, err := l.resolve(filePath)
	if err != nil {
		return nil, 0, err
	}
	file, err := os.Open(full)
	if err != nil {
		return nil, 0, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, 0, err
	}
	return file, info.Size(), nil
}

func (l *localStorage) Delete(_ context.Context, filePath string) error {
	full, err := l.resolve(filePath)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// ---------- SMB ----------

type smbStorage struct {
	host, port, share, root, user, password, domain string
}

func newSMBStorage(st model.Storage) *smbStorage {
	port := st.Config["port"]
	if port == "" {
		port = "445"
	}
	return &smbStorage{
		host:     st.Config["host"],
		port:     port,
		share:    st.Config["share"],
		root:     strings.Trim(st.Config["root"], "\\/"),
		user:     st.Config["username"],
		password: st.Config["password"],
		domain:   st.Config["domain"],
	}
}

func (s *smbStorage) connect(ctx context.Context) (*smb2.Session, *smb2.Share, error) {
	if s.host == "" || s.share == "" {
		return nil, nil, errors.New("SMB 需要配置主机与共享名")
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(s.host, s.port))
	if err != nil {
		return nil, nil, err
	}
	d := &smb2.Dialer{Initiator: &smb2.NTLMInitiator{User: s.user, Password: s.password, Domain: s.domain}}
	session, err := d.Dial(conn)
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	share, err := session.Mount(s.share)
	if err != nil {
		_ = session.Logoff()
		_ = conn.Close()
		return nil, nil, err
	}
	return session, share, nil
}

func (s *smbStorage) smbPath(rel string) string {
	base := s.root
	if base == "" {
		base = "."
	}
	if rel == "" {
		return base
	}
	return strings.TrimRight(base, "\\") + "\\" + strings.ReplaceAll(strings.TrimLeft(rel, "/\\"), "/", "\\")
}

func (s *smbStorage) Test(ctx context.Context) error {
	session, share, err := s.connect(ctx)
	if err != nil {
		return err
	}
	defer session.Logoff()
	defer share.Umount()
	_, err = share.Stat(s.smbPath(""))
	return err
}

func (s *smbStorage) List(ctx context.Context, dir string) ([]StorageEntry, error) {
	session, share, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer session.Logoff()
	defer share.Umount()
	infos, err := share.ReadDir(s.smbPath(dir))
	if err != nil {
		return nil, err
	}
	entries := make([]StorageEntry, 0, len(infos))
	for _, info := range infos {
		if strings.HasPrefix(info.Name(), ".") {
			continue
		}
		entries = append(entries, StorageEntry{
			Name:  info.Name(),
			Path:  path.Join(strings.Trim(dir, "/"), info.Name()),
			IsDir: info.IsDir(),
			Size:  info.Size(),
		})
	}
	return entries, nil
}

type smbFile struct {
	*smb2.File
	session *smb2.Session
	share   *smb2.Share
}

func (f *smbFile) Close() error {
	err := f.File.Close()
	_ = f.share.Umount()
	_ = f.session.Logoff()
	return err
}

func (s *smbStorage) Open(ctx context.Context, filePath string) (io.ReadCloser, int64, error) {
	session, share, err := s.connect(ctx)
	if err != nil {
		return nil, 0, err
	}
	file, err := share.Open(s.smbPath(filePath))
	if err != nil {
		_ = share.Umount()
		_ = session.Logoff()
		return nil, 0, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		_ = share.Umount()
		_ = session.Logoff()
		return nil, 0, err
	}
	return &smbFile{File: file, session: session, share: share}, info.Size(), nil
}

func (s *smbStorage) Delete(ctx context.Context, filePath string) error {
	session, share, err := s.connect(ctx)
	if err != nil {
		return err
	}
	defer session.Logoff()
	defer share.Umount()
	return share.Remove(s.smbPath(filePath))
}

// ---------- OpenList / Alist ----------

type alistStorage struct {
	baseURL string
	token   string
	root    string
}

func newAListStorage(st model.Storage) *alistStorage {
	return &alistStorage{
		baseURL: strings.TrimRight(st.Config["base_url"], "/"),
		token:   st.Config["token"],
		root:    strings.TrimRight(st.Config["root"], "/"),
	}
}

type alistResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (a *alistStorage) call(ctx context.Context, endpoint string, body any) (json.RawMessage, error) {
	if a.baseURL == "" {
		return nil, errors.New("请配置 OpenList/Alist 服务地址")
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.token != "" {
		req.Header.Set("Authorization", a.token)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var payload alistResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	if payload.Code != 200 {
		return nil, fmt.Errorf("接口返回错误(%d): %s", payload.Code, payload.Message)
	}
	return payload.Data, nil
}

func (a *alistStorage) fullPath(dir string) string {
	return path.Join("/", a.root, dir)
}

func (a *alistStorage) Test(ctx context.Context) error {
	_, err := a.call(ctx, "/api/fs/list", map[string]any{"path": a.fullPath(""), "password": "", "page": 1, "per_page": 1, "refresh": false})
	return err
}

func (a *alistStorage) List(ctx context.Context, dir string) ([]StorageEntry, error) {
	dirPath := a.fullPath(dir)
	data, err := a.call(ctx, "/api/fs/list", map[string]any{"path": dirPath, "password": "", "page": 1, "per_page": 500, "refresh": false})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Content []struct {
			Name  string `json:"name"`
			Size  int64  `json:"size"`
			IsDir bool   `json:"is_dir"`
		} `json:"content"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}
	entries := make([]StorageEntry, 0, len(parsed.Content))
	for _, item := range parsed.Content {
		entries = append(entries, StorageEntry{
			Name:  item.Name,
			Path:  path.Join(strings.Trim(dir, "/"), item.Name),
			IsDir: item.IsDir,
			Size:  item.Size,
		})
	}
	return entries, nil
}

func (a *alistStorage) Open(ctx context.Context, filePath string) (io.ReadCloser, int64, error) {
	full := a.fullPath(filePath)
	data, err := a.call(ctx, "/api/fs/get", map[string]any{"path": full, "password": ""})
	if err != nil {
		return nil, 0, err
	}
	var parsed struct {
		RawURL string `json:"raw_url"`
		URL    string `json:"url"`
		Size   int64  `json:"size"`
		Sign   string `json:"sign"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, 0, err
	}
	downloadURL := parsed.RawURL
	if downloadURL == "" && parsed.URL != "" {
		downloadURL = parsed.URL
		if !strings.HasPrefix(downloadURL, "http") {
			downloadURL = a.baseURL + downloadURL
		}
		if parsed.Sign != "" {
			separator := "?"
			if strings.Contains(downloadURL, "?") {
				separator = "&"
			}
			downloadURL += separator + "sign=" + url.QueryEscape(parsed.Sign)
		}
	}
	if downloadURL == "" {
		return nil, 0, errors.New("未获取到下载地址")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, 0, err
	}
	if a.token != "" && strings.HasPrefix(downloadURL, a.baseURL) {
		req.Header.Set("Authorization", a.token)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode >= 400 {
		_ = resp.Body.Close()
		return nil, 0, fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}
	size := resp.ContentLength
	if size <= 0 {
		size = parsed.Size
	}
	return resp.Body, size, nil
}

func (a *alistStorage) Delete(ctx context.Context, filePath string) error {
	full := a.fullPath(filePath)
	_, err := a.call(ctx, "/api/fs/remove", map[string]any{
		"dir":   path.Dir(full),
		"names": []string{path.Base(full)},
	})
	return err
}

// ---------- 阿里云盘 ----------

type aliyunStorage struct {
	baseURL     string
	accessToken string
	driveID     string
}

func newAliyunStorage(st model.Storage) *aliyunStorage {
	base := st.Config["base_url"]
	if base == "" {
		base = "https://openapi.alipan.com"
	}
	return &aliyunStorage{baseURL: strings.TrimRight(base, "/"), accessToken: st.Config["access_token"], driveID: st.Config["drive_id"]}
}

func (a *aliyunStorage) request(ctx context.Context, method, endpoint string, body any, out any) error {
	if a.accessToken == "" {
		return errors.New("请配置阿里云盘访问令牌")
	}
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+endpoint, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.accessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("阿里云盘接口错误(%d): %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (a *aliyunStorage) ensureDrive(ctx context.Context) (string, error) {
	if a.driveID != "" {
		return a.driveID, nil
	}
	var info struct {
		DefaultDriveID string `json:"default_drive_id"`
	}
	if err := a.request(ctx, http.MethodGet, "/adrive/v1.0/user/getDriveInfo", nil, &info); err != nil {
		return "", err
	}
	if info.DefaultDriveID == "" {
		return "", errors.New("未获取到默认网盘 ID")
	}
	a.driveID = info.DefaultDriveID
	return a.driveID, nil
}

func (a *aliyunStorage) Test(ctx context.Context) error {
	_, err := a.ensureDrive(ctx)
	return err
}

func (a *aliyunStorage) List(ctx context.Context, dir string) ([]StorageEntry, error) {
	driveID, err := a.ensureDrive(ctx)
	if err != nil {
		return nil, err
	}
	parent := dir
	if parent == "" {
		parent = "root"
	}
	var result struct {
		Items []struct {
			FileID string `json:"file_id"`
			Name   string `json:"name"`
			Type   string `json:"type"`
			Size   int64  `json:"size"`
		} `json:"items"`
	}
	body := map[string]any{"drive_id": driveID, "parent_file_id": parent, "limit": 200, "order_by": "name", "order_direction": "ASC"}
	if err := a.request(ctx, http.MethodPost, "/adrive/v1.0/openFile/list", body, &result); err != nil {
		return nil, err
	}
	entries := make([]StorageEntry, 0, len(result.Items))
	for _, item := range result.Items {
		entries = append(entries, StorageEntry{
			Name:  item.Name,
			Path:  item.FileID,
			IsDir: item.Type == "folder",
			Size:  item.Size,
		})
	}
	return entries, nil
}

func (a *aliyunStorage) Open(ctx context.Context, filePath string) (io.ReadCloser, int64, error) {
	driveID, err := a.ensureDrive(ctx)
	if err != nil {
		return nil, 0, err
	}
	var result struct {
		URL string `json:"url"`
	}
	body := map[string]any{"drive_id": driveID, "file_id": filePath, "expire_sec": 600}
	if err := a.request(ctx, http.MethodPost, "/adrive/v1.0/openFile/getDownloadUrl", body, &result); err != nil {
		return nil, 0, err
	}
	if result.URL == "" {
		return nil, 0, errors.New("未获取到阿里云盘下载地址")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, result.URL, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	return resp.Body, resp.ContentLength, nil
}

func (a *aliyunStorage) Delete(ctx context.Context, filePath string) error {
	driveID, err := a.ensureDrive(ctx)
	if err != nil {
		return err
	}
	body := map[string]any{"drive_id": driveID, "file_id": filePath}
	return a.request(ctx, http.MethodPost, "/adrive/v1.0/openFile/delete", body, nil)
}

// ---------- 115 网盘 ----------

type drive115Storage struct {
	baseURL string
	cookie  string
	rootCID string
}

func newDrive115Storage(st model.Storage) *drive115Storage {
	base := st.Config["base_url"]
	if base == "" {
		base = "https://webapi.115.com"
	}
	cid := st.Config["cid"]
	if cid == "" {
		cid = "0"
	}
	return &drive115Storage{baseURL: strings.TrimRight(base, "/"), cookie: st.Config["cookie"], rootCID: cid}
}

func (d *drive115Storage) get(ctx context.Context, endpoint string) ([]byte, error) {
	if d.cookie == "" {
		return nil, errors.New("请配置 115 Cookie")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.baseURL+endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", d.cookie)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("115 接口错误: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func (d *drive115Storage) Test(ctx context.Context) error {
	_, err := d.get(ctx, "/files?aid=1&cid="+url.QueryEscape(d.rootCID)+"&limit=1&offset=0&show_dir=1&format=json")
	return err
}

func (d *drive115Storage) List(ctx context.Context, dir string) ([]StorageEntry, error) {
	cid := dir
	if cid == "" {
		cid = d.rootCID
	}
	raw, err := d.get(ctx, "/files?aid=1&cid="+url.QueryEscape(cid)+"&limit=200&offset=0&show_dir=1&o=user_ptime&asc=0&format=json")
	if err != nil {
		return nil, err
	}
	var payload struct {
		State bool `json:"state"`
		Data  []struct {
			FID  string `json:"fid"`
			CID  string `json:"cid"`
			Name string `json:"n"`
			Size int64  `json:"s"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	entries := make([]StorageEntry, 0, len(payload.Data))
	for _, item := range payload.Data {
		isDir := item.FID == "" && item.CID != ""
		entryPath := item.FID
		if entryPath == "" {
			entryPath = item.CID
		}
		entries = append(entries, StorageEntry{Name: item.Name, Path: entryPath, IsDir: isDir, Size: item.Size})
	}
	return entries, nil
}

func (d *drive115Storage) Open(ctx context.Context, filePath string) (io.ReadCloser, int64, error) {
	raw, err := d.get(ctx, "/files/download?pickcode="+url.QueryEscape(filePath))
	if err != nil {
		return nil, 0, err
	}
	// 接口可能直接返回文件内容，也可能返回跳转地址。
	if trimmed := strings.TrimSpace(string(raw)); strings.HasPrefix(trimmed, "http") && len(trimmed) < 4096 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, trimmed, nil)
		if err != nil {
			return nil, 0, err
		}
		req.Header.Set("Cookie", d.cookie)
		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, 0, err
		}
		return resp.Body, resp.ContentLength, nil
	}
	return io.NopCloser(bytes.NewReader(raw)), int64(len(raw)), nil
}

func (d *drive115Storage) Delete(ctx context.Context, filePath string) error {
	if d.cookie == "" {
		return errors.New("请配置 115 Cookie")
	}
	form := url.Values{}
	form.Set("rid[0]", filePath)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.baseURL+"/rb/delete", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Cookie", d.cookie)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Atana/1.0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("115 接口错误: HTTP %d", resp.StatusCode)
	}
	var payload struct {
		State bool `json:"state"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err == nil && !payload.State {
		return errors.New("115 删除文件失败，请检查 Cookie 是否有效")
	}
	return nil
}

// ---------- 光鸭云盘 ----------

type guangyaStorage struct {
	baseURL string
	token   string
	rootID  string
}

func newGuangyaStorage(st model.Storage) *guangyaStorage {
	root := st.Config["root_id"]
	if root == "" {
		root = "0"
	}
	return &guangyaStorage{baseURL: strings.TrimRight(st.Config["base_url"], "/"), token: st.Config["token"], rootID: root}
}

func (g *guangyaStorage) get(ctx context.Context, endpoint string) ([]byte, error) {
	if g.baseURL == "" || g.token == "" {
		return nil, errors.New("请配置光鸭云盘接口地址与访问令牌")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.baseURL+endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("光鸭云盘接口错误(%d): %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return io.ReadAll(resp.Body)
}

func (g *guangyaStorage) Test(ctx context.Context) error {
	_, err := g.get(ctx, "/api/v1/user/me")
	return err
}

func (g *guangyaStorage) List(ctx context.Context, dir string) ([]StorageEntry, error) {
	parent := dir
	if parent == "" {
		parent = g.rootID
	}
	raw, err := g.get(ctx, "/api/v1/files?parent_id="+url.QueryEscape(parent)+"&page_size=200")
	if err != nil {
		return nil, err
	}
	var payload struct {
		Data struct {
			Items []struct {
				ID    string `json:"id"`
				Name  string `json:"name"`
				IsDir bool   `json:"is_dir"`
				Size  int64  `json:"size"`
			} `json:"items"`
		} `json:"data"`
		Items []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			IsDir bool   `json:"is_dir"`
			Size  int64  `json:"size"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	items := payload.Data.Items
	if len(items) == 0 {
		items = payload.Items
	}
	entries := make([]StorageEntry, 0, len(items))
	for _, item := range items {
		entries = append(entries, StorageEntry{Name: item.Name, Path: item.ID, IsDir: item.IsDir, Size: item.Size})
	}
	return entries, nil
}

func (g *guangyaStorage) Open(ctx context.Context, filePath string) (io.ReadCloser, int64, error) {
	raw, err := g.get(ctx, "/api/v1/files/"+url.PathEscape(filePath)+"/download")
	if err != nil {
		return nil, 0, err
	}
	var payload struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
		URL string `json:"url"`
	}
	_ = json.Unmarshal(raw, &payload)
	downloadURL := payload.Data.URL
	if downloadURL == "" {
		downloadURL = payload.URL
	}
	if downloadURL == "" {
		return io.NopCloser(bytes.NewReader(raw)), int64(len(raw)), nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	return resp.Body, resp.ContentLength, nil
}

// parseSize 用于展示辅助。
func parseSize(text string) int64 {
	value, _ := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	return value
}

func (g *guangyaStorage) Delete(ctx context.Context, filePath string) error {
	if g.baseURL == "" || g.token == "" {
		return errors.New("请配置光鸭云盘接口地址与访问令牌")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, g.baseURL+"/api/v1/files/"+url.PathEscape(filePath), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("光鸭云盘接口错误(%d): %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}
