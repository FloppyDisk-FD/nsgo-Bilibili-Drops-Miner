// Package notify implements multi-platform notification targets (Gotify, ServerChan, WeCom Bot, WeCom App).
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Logger receives warning messages from notification dispatch without leaking credentials.
type Logger func(format string, args ...any)

type target struct {
	raw    string
	parsed *url.URL
	kind   targetKind
}

type targetKind int

const (
	kindGotify targetKind = iota
	kindServerChan
	kindWeComBot
	kindWeComApp
)

// Notifier dispatches notifications to one or more configured URLs.
type Notifier struct {
	mu      sync.RWMutex
	urls    []string
	targets []target
	client  *http.Client
	logWarn Logger
}

// New creates a Notifier. If client is nil, a default 10s-timeout HTTP client is used.
func New(urls []string, client *http.Client) *Notifier {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	n := &Notifier{client: client}
	n.UpdateURLs(urls)
	return n
}

// SetLogger installs an optional warning logger.
func (n *Notifier) SetLogger(fn Logger) {
	n.mu.Lock()
	n.logWarn = fn
	n.mu.Unlock()
}

// UpdateURLs replaces the active notification endpoints.
func (n *Notifier) UpdateURLs(rawURLs []string) {
	cleaned := make([]string, 0, len(rawURLs))
	targets := make([]target, 0, len(rawURLs))
	for _, u := range rawURLs {
		trimmed := strings.TrimSpace(u)
		if trimmed == "" {
			continue
		}
		cleaned = append(cleaned, trimmed)
		if t, ok := parseTarget(trimmed); ok {
			targets = append(targets, t)
		}
	}
	n.mu.Lock()
	n.urls = cleaned
	n.targets = targets
	n.mu.Unlock()
}

// Enabled reports whether at least one valid built-in notification target is configured.
func (n *Notifier) Enabled() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return len(n.targets) > 0
}

// URLs returns a copy of the configured URL list.
func (n *Notifier) URLs() []string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return append([]string(nil), n.urls...)
}

// Notify sends title and body to every configured target, returning true if at least one succeeded.
func (n *Notifier) Notify(ctx context.Context, title, body string) bool {
	n.mu.RLock()
	targets := append([]target(nil), n.targets...)
	client := n.client
	warn := n.logWarn
	n.mu.RUnlock()

	if len(targets) == 0 {
		return false
	}
	if ctx == nil {
		ctx = context.Background()
	}
	sent := false
	for _, t := range targets {
		ok, err := t.send(ctx, client, title, body)
		if err != nil && warn != nil {
			warn("通知发送失败: %v", err)
		}
		if ok {
			sent = true
		}
	}
	return sent
}

func parseTarget(raw string) (target, bool) {
	u, err := url.Parse(raw)
	if err != nil {
		return target{}, false
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "gotify", "gotifys":
		return target{raw: raw, parsed: u, kind: kindGotify}, true
	case "schan":
		return target{raw: raw, parsed: u, kind: kindServerChan}, true
	case "wecombot":
		return target{raw: raw, parsed: u, kind: kindWeComBot}, true
	case "wxwork":
		return target{raw: raw, parsed: u, kind: kindWeComApp}, true
	case "http", "https":
		if strings.EqualFold(u.Host, "qyapi.weixin.qq.com") &&
			strings.TrimRight(u.Path, "/") == "/cgi-bin/webhook/send" &&
			u.Query().Get("key") != "" {
			return target{raw: raw, parsed: u, kind: kindWeComBot}, true
		}
	}
	return target{}, false
}

func (t target) send(ctx context.Context, client *http.Client, title, body string) (bool, error) {
	switch t.kind {
	case kindGotify:
		return t.sendGotify(ctx, client, title, body)
	case kindServerChan:
		return t.sendServerChan(ctx, client, title, body)
	case kindWeComBot:
		return t.sendWeComBot(ctx, client, title, body)
	case kindWeComApp:
		return t.sendWeComApp(ctx, client, title, body)
	default:
		return false, errors.New("unsupported notification target")
	}
}

func (t target) sendGotify(ctx context.Context, client *http.Client, title, body string) (bool, error) {
	path := strings.Trim(t.parsed.Path, "/")
	if t.parsed.Host == "" || path == "" {
		return false, errors.New("Gotify 通知 URL 缺少 host 或 token")
	}
	var prefix, token string
	if idx := strings.LastIndexByte(path, '/'); idx >= 0 {
		prefix = path[:idx]
		token = path[idx+1:]
	} else {
		token = path
	}
	if unesc, err := url.PathUnescape(token); err == nil {
		token = unesc
	}
	endpointPath := "/message"
	if prefix != "" {
		endpointPath = "/" + prefix + "/message"
	}
	scheme := "http"
	if strings.EqualFold(t.parsed.Scheme, "gotifys") {
		scheme = "https"
	}
	endpoint := fmt.Sprintf("%s://%s%s", scheme, t.parsed.Host, endpointPath)

	priority := 5
	pv := strings.ToLower(t.parsed.Query().Get("priority"))
	if pv != "" {
		if n, err := strconv.Atoi(pv); err == nil {
			priority = n
		} else {
			switch pv {
			case "low":
				priority = 1
			case "moderate":
				priority = 4
			case "normal":
				priority = 5
			case "high":
				priority = 8
			}
		}
	}

	payload, err := json.Marshal(map[string]any{
		"title":    title,
		"message":  body,
		"priority": priority,
	})
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gotify-Key", token)
	return doAndCheck(client, req)
}

func (t target) sendServerChan(ctx context.Context, client *http.Client, title, body string) (bool, error) {
	token := t.parsed.Host
	if token == "" {
		trimmed := strings.Trim(t.parsed.Path, "/")
		token, _, _ = strings.Cut(trimmed, "/")
	}
	if unesc, err := url.PathUnescape(token); err == nil {
		token = unesc
	}
	if token == "" {
		return false, errors.New("Server 酱通知 URL 缺少 SendKey")
	}
	endpoint := fmt.Sprintf("https://sctapi.ftqq.com/%s.send", url.PathEscape(token))
	form := url.Values{}
	form.Set("title", title)
	form.Set("desp", body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return doAndCheck(client, req)
}

func (t target) sendWeComBot(ctx context.Context, client *http.Client, title, body string) (bool, error) {
	var key string
	if strings.EqualFold(t.parsed.Scheme, "http") || strings.EqualFold(t.parsed.Scheme, "https") {
		key = t.parsed.Query().Get("key")
	} else {
		key = t.parsed.Host
		if key == "" {
			trimmed := strings.Trim(t.parsed.Path, "/")
			key, _, _ = strings.Cut(trimmed, "/")
		}
		if unesc, err := url.PathUnescape(key); err == nil {
			key = unesc
		}
	}
	if key == "" {
		return false, errors.New("企业微信群机器人通知 URL 缺少 key")
	}
	endpoint := "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=" + url.QueryEscape(key)
	payload, err := json.Marshal(map[string]any{
		"msgtype": "text",
		"text":    map[string]string{"content": formatContent(title, body)},
	})
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	return doAndCheck(client, req)
}

func (t target) sendWeComApp(ctx context.Context, client *http.Client, title, body string) (bool, error) {
	parts := make([]string, 0, 2)
	for _, p := range strings.Split(t.parsed.Path, "/") {
		if p != "" {
			if unesc, err := url.PathUnescape(p); err == nil {
				p = unesc
			}
			parts = append(parts, p)
		}
	}
	if t.parsed.Host == "" || len(parts) < 2 {
		return false, errors.New("企业微信应用通知 URL 需要 corpid/agentid/secret")
	}
	corpid := t.parsed.Host
	if unesc, err := url.PathUnescape(corpid); err == nil {
		corpid = unesc
	}
	agentIDStr, secret := parts[0], parts[1]
	q := t.parsed.Query()
	touser := q.Get("to")
	if touser == "" {
		touser = q.Get("touser")
	}
	if touser == "" {
		touser = "@all"
	}

	tokenURL := "https://qyapi.weixin.qq.com/cgi-bin/gettoken?corpid=" +
		url.QueryEscape(corpid) + "&corpsecret=" + url.QueryEscape(secret)
	tokenReq, err := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL, nil)
	if err != nil {
		return false, errors.New("构造企业微信 gettoken 请求失败")
	}
	tokenResp, err := client.Do(tokenReq)
	if err != nil {
		// Never return raw URL error containing corpsecret.
		return false, errors.New("企业微信 gettoken 网络请求失败")
	}
	defer tokenResp.Body.Close()
	if tokenResp.StatusCode >= 400 {
		return false, fmt.Errorf("企业微信 gettoken 失败: HTTP %d", tokenResp.StatusCode)
	}
	rawTokenBody, err := io.ReadAll(io.LimitReader(tokenResp.Body, 1<<20))
	if err != nil {
		return false, errors.New("读取企业微信 gettoken 响应失败")
	}
	var tokenPayload map[string]any
	if err := json.Unmarshal(rawTokenBody, &tokenPayload); err != nil {
		return false, errors.New("企业微信 gettoken 响应不是有效 JSON")
	}
	accessToken, _ := tokenPayload["access_token"].(string)
	if accessToken == "" {
		return false, fmt.Errorf("企业微信 access_token 获取失败: errcode=%v", tokenPayload["errcode"])
	}

	var agentID any = agentIDStr
	if n, err := strconv.Atoi(agentIDStr); err == nil {
		agentID = n
	}
	sendURL := "https://qyapi.weixin.qq.com/cgi-bin/message/send?access_token=" + url.QueryEscape(accessToken)
	sendBody, err := json.Marshal(map[string]any{
		"touser":  touser,
		"msgtype": "text",
		"agentid": agentID,
		"text":    map[string]string{"content": formatContent(title, body)},
		"safe":    0,
	})
	if err != nil {
		return false, err
	}
	sendReq, err := http.NewRequestWithContext(ctx, http.MethodPost, sendURL, bytes.NewReader(sendBody))
	if err != nil {
		return false, errors.New("构造企业微信 message/send 请求失败")
	}
	sendReq.Header.Set("Content-Type", "application/json")
	return doAndCheck(client, sendReq)
}

func formatContent(title, body string) string {
	if title != "" {
		return title + "\n\n" + body
	}
	return body
}

func doAndCheck(client *http.Client, req *http.Request) (bool, error) {
	resp, err := client.Do(req)
	if err != nil {
		return false, errors.New("通知 HTTP 请求失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, fmt.Errorf("通知发送失败，HTTP 状态码: %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || len(raw) == 0 {
		return true, nil
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		// Non-JSON 2xx responses are treated as success, matching Python notifier.
		return true, nil
	}
	for _, key := range []string{"errcode", "code"} {
		v, ok := payload[key]
		if !ok || v == nil {
			continue
		}
		if num, ok := v.(float64); ok && num != 0 {
			return false, fmt.Errorf("通知发送失败，%s=%v errmsg=%v", key, num, payload["errmsg"])
		}
	}
	return true, nil
}
