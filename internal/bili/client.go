package bili

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/config"
)

// DefaultUserAgent matches the desktop Chrome User-Agent used by BiliBiliDropsMiner.
const DefaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"

// Client is a thread-safe Bilibili API client for one account session.
type Client struct {
	http      *http.Client
	userAgent string
	liveBUVID string
	liveUUID  string
	nowFunc   func() time.Time

	mu           sync.RWMutex
	cookieMap    map[string]string
	cookieHeader string
	biliJCT      string
	wbiImgKey    string
	wbiSubKey    string
	hasWBI       bool

	logDebug func(format string, args ...any)
	logInfo  func(format string, args ...any)
	logWarn  func(format string, args ...any)
}

// NewClient constructs a Bilibili API client. Passing nil for httpClient uses a 20s timeout client.
func NewClient(cookie string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	c := &Client{
		http:      httpClient,
		userAgent: DefaultUserAgent,
		liveBUVID: generateLiveBUVID(),
		liveUUID:  newUUIDv4(),
		nowFunc:   time.Now,
	}
	c.UpdateCookie(cookie)
	return c
}

// SetLoggers wires optional debug/info/warn callbacks.
func (c *Client) SetLoggers(debug, info, warn func(string, ...any)) {
	c.mu.Lock()
	c.logDebug = debug
	c.logInfo = info
	c.logWarn = warn
	c.mu.Unlock()
}

func (c *Client) debugf(format string, args ...any) {
	c.mu.RLock()
	fn := c.logDebug
	c.mu.RUnlock()
	if fn != nil {
		fn(format, args...)
	}
}

func (c *Client) infof(format string, args ...any) {
	c.mu.RLock()
	fn := c.logInfo
	c.mu.RUnlock()
	if fn != nil {
		fn(format, args...)
	}
}

func (c *Client) warnf(format string, args ...any) {
	c.mu.RLock()
	fn := c.logWarn
	c.mu.RUnlock()
	if fn != nil {
		fn(format, args...)
	}
}

func generateLiveBUVID() string {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(16), nil)
	n, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return fmt.Sprintf("AUTO%016d", time.Now().UnixNano()%1e16)
	}
	return fmt.Sprintf("AUTO%016d", n.Int64())
}

func newUUIDv4() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		now := time.Now().UnixNano()
		for i := range b {
			b[i] = byte(now >> (uint(i%8) * 8))
		}
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// UpdateCookie replaces the active cookie and invalidates cached WBI keys.
func (c *Client) UpdateCookie(cookie string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cm := config.ParseCookie(cookie)
	if cm["buvid3"] == "" {
		if prev := c.cookieMap["buvid3"]; prev != "" {
			cm["buvid3"] = prev
		} else {
			cm["buvid3"] = newUUIDv4() + "infoc"
		}
	}
	c.cookieMap = cm
	c.cookieHeader = config.JoinCookie(cm)
	c.biliJCT = cm["bili_jct"]
	c.hasWBI = false
	c.wbiImgKey = ""
	c.wbiSubKey = ""
}

// CookieHeader returns the current normalized Cookie header string.
func (c *Client) CookieHeader() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cookieHeader
}

// BiliJCT returns the current CSRF token (bili_jct).
func (c *Client) BiliJCT() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.biliJCT
}

func (c *Client) defaultHeaders() http.Header {
	h := http.Header{}
	h.Set("User-Agent", c.userAgent)
	h.Set("Referer", "https://www.bilibili.com/")
	h.Set("Origin", "https://www.bilibili.com")
	h.Set("Cookie", c.CookieHeader())
	return h
}

func (c *Client) liveHeaders(roomID int, lite bool) http.Header {
	referer := fmt.Sprintf("https://live.bilibili.com/%d", roomID)
	if lite {
		referer = fmt.Sprintf("https://live.bilibili.com/blanc/%d?liteVersion=true", roomID)
	}
	h := http.Header{}
	h.Set("Referer", referer)
	h.Set("Origin", "https://live.bilibili.com")
	h.Set("User-Agent", c.userAgent)
	h.Set("Cookie", c.CookieHeader())
	return h
}

func (c *Client) missionHeaders(taskID string) http.Header {
	h := http.Header{}
	h.Set("Referer", "https://www.bilibili.com/blackboard/era/award-exchange.html?task_id="+rfc3986Quote(taskID))
	h.Set("Origin", "https://www.bilibili.com")
	h.Set("User-Agent", c.userAgent)
	h.Set("Cookie", c.CookieHeader())
	return h
}

// IsRateLimitedPayload checks Bilibili rate-limit codes and Chinese messages.
func IsRateLimitedPayload(payload map[string]any) bool {
	code := fmt.Sprint(payload["code"])
	msg, _ := payload["message"].(string)
	return code == "-702" || code == "-509" || strings.Contains(msg, "频率") || strings.Contains(msg, "频繁")
}

func isTransientError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "eof") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "broken pipe") ||
		strings.Contains(msg, "temporarily unavailable")
}

func (c *Client) doWithTransientRetry(ctx context.Context, method, rawURL string, buildReq func() (*http.Request, error)) (*http.Response, error) {
	delays := []time.Duration{350 * time.Millisecond, 800 * time.Millisecond}
	attempts := len(delays) + 1
	for i := 1; i <= attempts; i++ {
		req, err := buildReq()
		if err != nil {
			return nil, err
		}
		resp, err := c.http.Do(req)
		if err == nil {
			return resp, nil
		}
		if i >= attempts || !isTransientError(err) {
			return nil, err
		}
		c.debugf("%s %s 网络瞬时异常(%d/%d): %s，%v 后重试", method, SanitizeURL(rawURL), i, attempts, SanitizeError(err), delays[i-1])
		timer := time.NewTimer(delays[i-1])
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, errors.New("unreachable retry state")
}

func readJSONPayload(resp *http.Response, method string) (map[string]any, error) {
	defer resp.Body.Close()
	if err := checkStatus(resp, method); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("%s 响应不是有效 JSON: %w", method, err)
	}
	return payload, nil
}

// Nav calls /x/web-interface/nav and validates the response code is 0 or -101.
func (c *Client) Nav(ctx context.Context) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bilibili.com/x/web-interface/nav", nil)
	if err != nil {
		return nil, err
	}
	req.Header = c.defaultHeaders()
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	payload, err := readJSONPayload(resp, http.MethodGet)
	if err != nil {
		return nil, err
	}
	code := toInt64(payload["code"])
	if code != 0 && code != -101 {
		b, _ := json.Marshal(payload)
		return nil, fmt.Errorf("登录状态异常: %s", string(b))
	}
	return payload, nil
}

// GetSelfInfo returns whether the active cookie is logged in and its UID/username.
func (c *Client) GetSelfInfo(ctx context.Context) (SelfInfo, error) {
	payload, err := c.Nav(ctx)
	if err != nil {
		return SelfInfo{}, err
	}
	data, _ := payload["data"].(map[string]any)
	isLogin, _ := data["isLogin"].(bool)
	if !isLogin {
		return SelfInfo{}, nil
	}
	uid := toInt64(data["mid"])
	uname, _ := data["uname"].(string)
	if uid <= 0 {
		return SelfInfo{LoggedIn: false, UName: uname}, nil
	}
	return SelfInfo{LoggedIn: true, UID: uid, UName: uname}, nil
}

// GetWBIKeys returns cached or freshly fetched WBI keys.
func (c *Client) GetWBIKeys(ctx context.Context) (string, string, error) {
	c.mu.RLock()
	if c.hasWBI {
		img, sub := c.wbiImgKey, c.wbiSubKey
		c.mu.RUnlock()
		return img, sub, nil
	}
	c.mu.RUnlock()

	payload, err := c.Nav(ctx)
	if err != nil {
		return "", "", err
	}
	img, sub, err := ParseWBIKeysFromNav(payload)
	if err != nil {
		return "", "", err
	}
	c.mu.Lock()
	c.wbiImgKey = img
	c.wbiSubKey = sub
	c.hasWBI = true
	c.mu.Unlock()
	return img, sub, nil
}

func (c *Client) clearWBICache() {
	c.mu.Lock()
	c.hasWBI = false
	c.wbiImgKey = ""
	c.wbiSubKey = ""
	c.mu.Unlock()
}

// SignedJSON executes a WBI-signed request, retrying once with fresh WBI keys on non-zero code (unless rate-limited).
func (c *Client) SignedJSON(ctx context.Context, method, baseURL string, params map[string]string, headers http.Header, contentType string, body []byte) (map[string]any, error) {
	var payload map[string]any
	for retry := range 2 {
		imgKey, subKey, err := c.GetWBIKeys(ctx)
		if err != nil {
			return nil, err
		}
		signed := SignWBIParams(params, imgKey, subKey, c.nowFunc().Unix())
		fullURL := baseURL + "?" + EncodeQuery(signed)
		resp, err := c.doWithTransientRetry(ctx, method, fullURL, func() (*http.Request, error) {
			var r io.Reader
			if body != nil {
				r = bytes.NewReader(body)
			}
			req, err := http.NewRequestWithContext(ctx, method, fullURL, r)
			if err != nil {
				return nil, err
			}
			if headers != nil {
				req.Header = headers.Clone()
			} else {
				req.Header = c.defaultHeaders()
			}
			if contentType != "" {
				req.Header.Set("Content-Type", contentType)
			}
			return req, nil
		})
		if err != nil {
			return nil, err
		}
		payload, err = readJSONPayload(resp, method)
		if err != nil {
			return nil, err
		}
		if toInt64(payload["code"]) == 0 {
			return payload, nil
		}
		if retry > 0 || IsRateLimitedPayload(payload) {
			break
		}
		c.clearWBICache()
	}
	return payload, nil
}

// GetLiveRoomInfo retrieves room metadata needed for x25Kn heartbeats.
func (c *Client) GetLiveRoomInfo(ctx context.Context, roomID int) (LiveRoomInfo, error) {
	payload, err := c.SignedJSON(
		ctx,
		http.MethodGet,
		"https://api.live.bilibili.com/xlive/web-room/v1/index/getInfoByRoom",
		map[string]string{
			"room_id":      fmt.Sprintf("%d", roomID),
			"web_location": "444.8",
		},
		c.liveHeaders(roomID, false),
		"",
		nil,
	)
	if err != nil {
		return LiveRoomInfo{}, err
	}
	if toInt64(payload["code"]) != 0 {
		return LiveRoomInfo{}, fmt.Errorf("获取直播间信息失败 room_id=%d: %v", roomID, payload["message"])
	}
	data, _ := payload["data"].(map[string]any)
	roomInfo, _ := data["room_info"].(map[string]any)
	realRoomID := int(toInt64(roomInfo["room_id"]))
	if realRoomID <= 0 {
		realRoomID = roomID
	}
	ruid := toInt64(roomInfo["uid"])
	parentAreaID := int(toInt64(roomInfo["parent_area_id"]))
	areaID := int(toInt64(roomInfo["area_id"]))
	liveStatus := int(toInt64(roomInfo["live_status"]))
	if realRoomID <= 0 || ruid <= 0 {
		return LiveRoomInfo{}, fmt.Errorf("直播间信息不完整 room_id=%d", roomID)
	}
	if parentAreaID <= 0 || areaID <= 0 {
		return LiveRoomInfo{}, fmt.Errorf("直播分区信息缺失 room_id=%d parent_area_id=%d area_id=%d", roomID, parentAreaID, areaID)
	}
	return LiveRoomInfo{
		RoomID:       realRoomID,
		RUID:         ruid,
		ParentAreaID: parentAreaID,
		AreaID:       areaID,
		LiveStatus:   liveStatus,
	}, nil
}

func (c *Client) getRoomInfoPayload(ctx context.Context, roomID int) (map[string]any, error) {
	fullURL := fmt.Sprintf("https://api.live.bilibili.com/room/v1/Room/get_info?room_id=%d", roomID)
	resp, err := c.doWithTransientRetry(ctx, http.MethodGet, fullURL, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header = c.liveHeaders(roomID, false)
		return req, nil
	})
	if err != nil {
		return nil, err
	}
	return readJSONPayload(resp, http.MethodGet)
}

// GetRoomTitle returns the title of a live room.
func (c *Client) GetRoomTitle(ctx context.Context, roomID int) (string, error) {
	payload, err := c.getRoomInfoPayload(ctx, roomID)
	if err != nil {
		return "", err
	}
	if toInt64(payload["code"]) != 0 {
		return "", errors.New("获取直播间名称失败")
	}
	data, _ := payload["data"].(map[string]any)
	title, _ := data["title"].(string)
	return strings.TrimSpace(title), nil
}

// GetRoomOwnerUID returns the streamer UID for roomID.
func (c *Client) GetRoomOwnerUID(ctx context.Context, roomID int) (int64, error) {
	payload, err := c.getRoomInfoPayload(ctx, roomID)
	if err != nil {
		return 0, err
	}
	if toInt64(payload["code"]) != 0 {
		return 0, fmt.Errorf("获取直播间 UID 失败 room_id=%d: %v", roomID, payload["message"])
	}
	data, _ := payload["data"].(map[string]any)
	ruid := toInt64(data["uid"])
	if ruid <= 0 {
		return 0, fmt.Errorf("直播间 UID 缺失 room_id=%d", roomID)
	}
	return ruid, nil
}

// GetLiveWatchTime queries GuardActive real-time watch time for roomID.
func (c *Client) GetLiveWatchTime(ctx context.Context, roomID int, ruid int64) (LiveWatchTime, error) {
	resolvedRUID := ruid
	if resolvedRUID <= 0 {
		var err error
		resolvedRUID, err = c.GetRoomOwnerUID(ctx, roomID)
		if err != nil {
			return LiveWatchTime{}, err
		}
	}
	fullURL := fmt.Sprintf("https://api.live.bilibili.com/xlive/general-interface/v1/guard/GuardActive?ruid=%d&platform=pc", resolvedRUID)
	resp, err := c.doWithTransientRetry(ctx, http.MethodGet, fullURL, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header = c.liveHeaders(roomID, false)
		return req, nil
	})
	if err != nil {
		return LiveWatchTime{}, err
	}
	payload, err := readJSONPayload(resp, http.MethodGet)
	if err != nil {
		return LiveWatchTime{}, err
	}
	if toInt64(payload["code"]) != 0 {
		return LiveWatchTime{}, fmt.Errorf("获取实时观看时长失败 ruid=%d: %v", resolvedRUID, payload["message"])
	}
	data, _ := payload["data"].(map[string]any)
	wt := toInt64(data["watch_time"])
	if wt < 0 {
		wt = 0
	}
	rusername, _ := data["rusername"].(string)
	return LiveWatchTime{
		RoomID:    roomID,
		RUID:      resolvedRUID,
		WatchTime: wt,
		RUsername: strings.TrimSpace(rusername),
	}, nil
}

// RoomEntryAction reports entering a live room before starting x25Kn heartbeats.
func (c *Client) RoomEntryAction(ctx context.Context, roomID int) error {
	csrf := c.BiliJCT()
	if csrf == "" {
		return errors.New("cookie 缺少 bili_jct，无法上报 roomEntryAction")
	}
	body, err := json.Marshal(map[string]any{
		"room_id":  roomID,
		"platform": "pc",
	})
	if err != nil {
		return err
	}
	payload, err := c.SignedJSON(
		ctx,
		http.MethodPost,
		"https://api.live.bilibili.com/xlive/web-room/v1/index/roomEntryAction",
		map[string]string{"csrf": csrf},
		c.liveHeaders(roomID, false),
		"application/json",
		body,
	)
	if err != nil {
		return err
	}
	if toInt64(payload["code"]) != 0 {
		return fmt.Errorf("roomEntryAction 失败 room_id=%d: %v", roomID, payload["message"])
	}
	return nil
}
