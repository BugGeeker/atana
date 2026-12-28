package providers

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"atana/internal/model"

	"github.com/google/uuid"
)

type Translator interface {
	Test(ctx context.Context) error
	Translate(ctx context.Context, text, source, target string) (string, error)
}

func BuildTranslator(p model.TranslateProvider) (Translator, error) {
	switch p.Type {
	case "google":
		return &googleTranslator{cfg: p.Config}, nil
	case "microsoft":
		return &microsoftTranslator{cfg: p.Config}, nil
	case "baidu":
		return &baiduTranslator{cfg: p.Config}, nil
	case "youdao":
		return &youdaoTranslator{cfg: p.Config}, nil
	case "ai":
		return &aiTranslator{cfg: p.Config}, nil
	default:
		return nil, fmt.Errorf("不支持的翻译服务类型: %s", p.Type)
	}
}

func translateHTTPClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second}
}

func doTranslateRequest(ctx context.Context, method, endpoint string, headers map[string]string, body []byte, contentType string) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := translateHTTPClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("翻译接口返回 HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return raw, nil
}

// ---------- Google 翻译（免费网页接口） ----------

type googleTranslator struct {
	cfg map[string]string
}

func (g *googleTranslator) endpoint() string {
	if base := g.cfg["base_url"]; base != "" {
		return strings.TrimRight(base, "/")
	}
	return "https://translate.googleapis.com"
}

func (g *googleTranslator) Translate(ctx context.Context, text, source, target string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	if source == "" || source == "auto" {
		source = "auto"
	}
	if target == "" {
		target = "zh-CN"
	}
	query := url.Values{}
	query.Set("client", "gtx")
	query.Set("sl", source)
	query.Set("tl", target)
	query.Set("dt", "t")
	query.Set("q", text)
	raw, err := doTranslateRequest(ctx, http.MethodGet, g.endpoint()+"/translate_a/single?"+query.Encode(), nil, nil, "")
	if err != nil {
		return "", err
	}
	var payload []any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("解析 Google 翻译响应失败: %w", err)
	}
	var builder strings.Builder
	if len(payload) > 0 {
		if segments, ok := payload[0].([]any); ok {
			for _, segment := range segments {
				if parts, ok := segment.([]any); ok && len(parts) > 0 {
					if piece, ok := parts[0].(string); ok {
						builder.WriteString(piece)
					}
				}
			}
		}
	}
	if builder.Len() == 0 {
		return "", errors.New("Google 翻译未返回译文")
	}
	return builder.String(), nil
}

func (g *googleTranslator) Test(ctx context.Context) error {
	_, err := g.Translate(ctx, "hello", "en", "zh-CN")
	return err
}

// ---------- 微软翻译 ----------

type microsoftTranslator struct {
	cfg map[string]string
}

func (m *microsoftTranslator) endpoint() string {
	if base := m.cfg["endpoint"]; base != "" {
		return strings.TrimRight(base, "/")
	}
	if base := m.cfg["base_url"]; base != "" {
		return strings.TrimRight(base, "/")
	}
	return "https://api.cognitive.microsofttranslator.com"
}

func (m *microsoftTranslator) Translate(ctx context.Context, text, source, target string) (string, error) {
	key := m.cfg["api_key"]
	if key == "" {
		return "", errors.New("请配置微软翻译 API Key")
	}
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	if target == "" {
		target = "zh-Hans"
	}
	if target == "zh-CN" {
		target = "zh-Hans"
	}
	endpoint := m.endpoint() + "/translate?api-version=3.0&to=" + url.QueryEscape(target)
	if source != "" && source != "auto" {
		endpoint += "&from=" + url.QueryEscape(source)
	}
	body, _ := json.Marshal([]map[string]string{{"Text": text}})
	headers := map[string]string{
		"Ocp-Apim-Subscription-Key": key,
	}
	if region := m.cfg["region"]; region != "" {
		headers["Ocp-Apim-Subscription-Region"] = region
	}
	raw, err := doTranslateRequest(ctx, http.MethodPost, endpoint, headers, body, "application/json")
	if err != nil {
		return "", err
	}
	var payload []struct {
		Translations []struct {
			Text string `json:"text"`
		} `json:"translations"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("解析微软翻译响应失败: %w", err)
	}
	if len(payload) == 0 || len(payload[0].Translations) == 0 {
		return "", errors.New("微软翻译未返回译文")
	}
	return payload[0].Translations[0].Text, nil
}

func (m *microsoftTranslator) Test(ctx context.Context) error {
	_, err := m.Translate(ctx, "hello", "en", "zh-Hans")
	return err
}

// ---------- 百度翻译 ----------

type baiduTranslator struct {
	cfg map[string]string
}

func baiduLanguage(target string) string {
	switch strings.ToLower(target) {
	case "", "zh", "zh-cn", "zh-hans", "zh_cn":
		return "zh"
	case "zh-tw", "zh-hant", "cht":
		return "cht"
	case "en", "en-us", "en-gb":
		return "en"
	case "ja", "jp":
		return "jp"
	case "ko", "kor":
		return "kor"
	case "fr":
		return "fra"
	case "de":
		return "de"
	case "ru":
		return "ru"
	}
	return "zh"
}

func (b *baiduTranslator) Translate(ctx context.Context, text, source, target string) (string, error) {
	appID := b.cfg["app_id"]
	secret := b.cfg["secret_key"]
	if appID == "" || secret == "" {
		return "", errors.New("请配置百度翻译 APP ID 与密钥")
	}
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	endpoint := b.cfg["base_url"]
	if endpoint == "" {
		endpoint = "https://fanyi-api.baidu.com/api/trans/vip/translate"
	}
	salt := uuid.NewString()
	sign := md5.Sum([]byte(appID + text + salt + secret))
	query := url.Values{}
	query.Set("q", text)
	query.Set("from", "auto")
	query.Set("to", baiduLanguage(target))
	query.Set("appid", appID)
	query.Set("salt", salt)
	query.Set("sign", hex.EncodeToString(sign[:]))
	raw, err := doTranslateRequest(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil, nil, "")
	if err != nil {
		return "", err
	}
	var payload struct {
		ErrorCode string `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
		Result    []struct {
			Dst string `json:"dst"`
		} `json:"trans_result"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("解析百度翻译响应失败: %w", err)
	}
	if payload.ErrorCode != "" && payload.ErrorCode != "52000" {
		return "", fmt.Errorf("百度翻译错误(%s): %s", payload.ErrorCode, payload.ErrorMsg)
	}
	parts := make([]string, 0, len(payload.Result))
	for _, item := range payload.Result {
		parts = append(parts, item.Dst)
	}
	if len(parts) == 0 {
		return "", errors.New("百度翻译未返回译文")
	}
	return strings.Join(parts, "\n"), nil
}

func (b *baiduTranslator) Test(ctx context.Context) error {
	_, err := b.Translate(ctx, "hello", "en", "zh")
	return err
}

// ---------- 有道翻译 ----------

type youdaoTranslator struct {
	cfg map[string]string
}

func youdaoLanguage(target string) string {
	switch strings.ToLower(target) {
	case "", "zh", "zh-cn", "zh-hans":
		return "zh-CHS"
	case "zh-tw", "zh-hant":
		return "zh-CHT"
	case "en", "en-us", "en-gb":
		return "en"
	case "ja", "jp":
		return "ja"
	case "ko", "kor":
		return "ko"
	case "fr":
		return "fr"
	case "de":
		return "de"
	case "ru":
		return "ru"
	}
	return "zh-CHS"
}

func truncateYoudao(q string) string {
	runes := []rune(q)
	if len(runes) <= 20 {
		return q
	}
	return string(runes[:10]) + fmt.Sprintf("%d", len(runes)) + string(runes[len(runes)-10:])
}

func (y *youdaoTranslator) Translate(ctx context.Context, text, source, target string) (string, error) {
	appKey := y.cfg["app_key"]
	appSecret := y.cfg["app_secret"]
	if appKey == "" || appSecret == "" {
		return "", errors.New("请配置有道翻译 App Key 与 App Secret")
	}
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	endpoint := y.cfg["base_url"]
	if endpoint == "" {
		endpoint = "https://openapi.youdao.com/api"
	}
	salt := uuid.NewString()
	curtime := fmt.Sprintf("%d", time.Now().Unix())
	signInput := appKey + truncateYoudao(text) + salt + curtime + appSecret
	hash := sha256.Sum256([]byte(signInput))
	form := url.Values{}
	form.Set("q", text)
	form.Set("from", "auto")
	form.Set("to", youdaoLanguage(target))
	form.Set("appKey", appKey)
	form.Set("salt", salt)
	form.Set("sign", hex.EncodeToString(hash[:]))
	form.Set("signType", "v3")
	form.Set("curtime", curtime)
	raw, err := doTranslateRequest(ctx, http.MethodPost, endpoint, nil, []byte(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return "", err
	}
	var payload struct {
		ErrorCode   string   `json:"errorCode"`
		Translation []string `json:"translation"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("解析有道翻译响应失败: %w", err)
	}
	if payload.ErrorCode != "" && payload.ErrorCode != "0" {
		return "", fmt.Errorf("有道翻译错误码: %s", payload.ErrorCode)
	}
	if len(payload.Translation) == 0 {
		return "", errors.New("有道翻译未返回译文")
	}
	return strings.Join(payload.Translation, "\n"), nil
}

func (y *youdaoTranslator) Test(ctx context.Context) error {
	_, err := y.Translate(ctx, "hello", "en", "zh-CHS")
	return err
}

// ---------- AI 翻译（兼容 OpenAI 协议） ----------

type aiTranslator struct {
	cfg map[string]string
}

func (a *aiTranslator) Translate(ctx context.Context, text, source, target string) (string, error) {
	apiKey := a.cfg["api_key"]
	if apiKey == "" {
		return "", errors.New("请配置 AI 翻译 API Key")
	}
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	base := a.cfg["base_url"]
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	modelName := a.cfg["model"]
	if modelName == "" {
		modelName = "gpt-4o-mini"
	}
	if target == "" {
		target = "zh-CN"
	}
	system := fmt.Sprintf("你是一名专业影视字幕与元数据翻译。请将用户提供的文本翻译为 %s，只输出译文，不要添加解释或引号。", target)
	body := map[string]any{
		"model": modelName,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": text},
		},
		"temperature": 0.2,
	}
	rawBody, _ := json.Marshal(body)
	raw, err := doTranslateRequest(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/chat/completions", map[string]string{
		"Authorization": "Bearer " + apiKey,
	}, rawBody, "application/json")
	if err != nil {
		return "", err
	}
	var payload struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("解析 AI 翻译响应失败: %w", err)
	}
	if len(payload.Choices) == 0 || strings.TrimSpace(payload.Choices[0].Message.Content) == "" {
		return "", errors.New("AI 翻译未返回译文")
	}
	return strings.TrimSpace(payload.Choices[0].Message.Content), nil
}

func (a *aiTranslator) Test(ctx context.Context) error {
	_, err := a.Translate(ctx, "hello", "en", "zh-CN")
	return err
}
