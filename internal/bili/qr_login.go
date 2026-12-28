package bili

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"rsc.io/qr"
)

const (
	QRGenerateURL = "https://passport.bilibili.com/x/passport-login/web/qrcode/generate"
	QRPollURL     = "https://passport.bilibili.com/x/passport-login/web/qrcode/poll"
)

var (
	loginCookieNames         = []string{"SESSDATA", "bili_jct", "DedeUserID", "DedeUserID__ckMd5", "buvid3", "b_nut", "sid"}
	requiredLoginCookieNames = []string{"SESSDATA", "DedeUserID", "bili_jct"}
)

// QRLoginStatus maps Bilibili QR login poll status codes.
type QRLoginStatus int

const (
	QRStatusSuccess          QRLoginStatus = 0
	QRStatusExpired          QRLoginStatus = 86038
	QRStatusConfirmedPending QRLoginStatus = 86090
	QRStatusUnscanned        QRLoginStatus = 86101
)

// QRLoginChallenge contains the QR code URL and polling key returned by Generate.
type QRLoginChallenge struct {
	URL string
	Key string
}

// QRPollResult holds the status and resulting Cookie string on success.
type QRPollResult struct {
	Status QRLoginStatus
	Cookie string
}

// QRLoginClient manages one Bilibili QR login session with its own cookie jar.
type QRLoginClient struct {
	http *http.Client
	jar  *cookiejar.Jar
}

// NewQRLoginClient constructs a QR login session client. transport may be nil.
func NewQRLoginClient(transport http.RoundTripper) *QRLoginClient {
	jar, _ := cookiejar.New(nil)
	return &QRLoginClient{
		jar: jar,
		http: &http.Client{
			Jar:       jar,
			Transport: transport,
			Timeout:   10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (q *QRLoginClient) qrHeaders() http.Header {
	h := http.Header{}
	h.Set("User-Agent", DefaultUserAgent)
	h.Set("Referer", "https://passport.bilibili.com/login")
	h.Set("Accept", "application/json, text/plain, */*")
	return h
}

func qrPayloadData(payload map[string]any, operation string) (map[string]any, error) {
	if payload == nil {
		return nil, fmt.Errorf("%s响应格式无效", operation)
	}
	rawCode, ok := payload["code"]
	if !ok {
		return nil, fmt.Errorf("%s响应缺少有效状态码", operation)
	}
	if _, isBool := rawCode.(bool); isBool {
		return nil, fmt.Errorf("%s响应缺少有效状态码", operation)
	}
	codeNum, ok := rawCode.(float64)
	if !ok {
		return nil, fmt.Errorf("%s响应缺少有效状态码", operation)
	}
	if int(codeNum) != 0 {
		return nil, fmt.Errorf("%s失败（接口状态异常）", operation)
	}
	data, ok := payload["data"].(map[string]any)
	if !ok || data == nil {
		return nil, fmt.Errorf("%s响应缺少 data", operation)
	}
	return data, nil
}

// Generate starts a new QR login challenge.
func (q *QRLoginClient) Generate(ctx context.Context) (QRLoginChallenge, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, QRGenerateURL, nil)
	if err != nil {
		return QRLoginChallenge{}, err
	}
	req.Header = q.qrHeaders()
	resp, err := q.http.Do(req)
	if err != nil {
		return QRLoginChallenge{}, errors.New("网络请求失败，请检查网络后重试")
	}
	defer resp.Body.Close()
	if err := checkStatus(resp, http.MethodGet); err != nil {
		return QRLoginChallenge{}, errors.New("生成二维码 HTTP 请求失败")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return QRLoginChallenge{}, errors.New("读取二维码响应失败")
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return QRLoginChallenge{}, errors.New("生成二维码响应不是有效 JSON")
	}
	data, err := qrPayloadData(payload, "生成二维码")
	if err != nil {
		return QRLoginChallenge{}, err
	}
	qrURL, _ := data["url"].(string)
	key, _ := data["qrcode_key"].(string)
	if !strings.HasPrefix(qrURL, "https://") {
		return QRLoginChallenge{}, errors.New("生成二维码响应缺少有效地址")
	}
	if strings.TrimSpace(key) == "" {
		return QRLoginChallenge{}, errors.New("生成二维码响应缺少有效标识")
	}
	return QRLoginChallenge{URL: qrURL, Key: key}, nil
}

// Poll checks the status of an active QR login challenge.
func (q *QRLoginClient) Poll(ctx context.Context, key string) (QRPollResult, error) {
	pollURL := QRPollURL + "?qrcode_key=" + url.QueryEscape(key)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pollURL, nil)
	if err != nil {
		return QRPollResult{}, err
	}
	req.Header = q.qrHeaders()
	resp, err := q.http.Do(req)
	if err != nil {
		return QRPollResult{}, errors.New("网络请求失败，请检查网络后重试")
	}
	defer resp.Body.Close()
	if err := checkStatus(resp, http.MethodGet); err != nil {
		return QRPollResult{}, errors.New("查询扫码状态 HTTP 请求失败")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return QRPollResult{}, errors.New("读取扫码状态响应失败")
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return QRPollResult{}, errors.New("查询扫码状态响应不是有效 JSON")
	}
	data, err := qrPayloadData(payload, "查询扫码状态")
	if err != nil {
		return QRPollResult{}, err
	}
	rawCode, ok := data["code"]
	if !ok {
		return QRPollResult{}, errors.New("查询扫码状态响应缺少有效状态码")
	}
	if _, isBool := rawCode.(bool); isBool {
		return QRPollResult{}, errors.New("查询扫码状态响应缺少有效状态码")
	}
	codeNum, ok := rawCode.(float64)
	if !ok {
		return QRPollResult{}, errors.New("查询扫码状态响应缺少有效状态码")
	}
	status := QRLoginStatus(int(codeNum))
	switch status {
	case QRStatusUnscanned, QRStatusConfirmedPending, QRStatusExpired:
		return QRPollResult{Status: status}, nil
	case QRStatusSuccess:
		cookieStr, err := buildLoginCookieString(resp.Cookies(), q.jar, req.URL)
		if err != nil {
			return QRPollResult{}, err
		}
		return QRPollResult{Status: status, Cookie: cookieStr}, nil
	default:
		return QRPollResult{}, fmt.Errorf("未知扫码状态码：%d", int(codeNum))
	}
}

func buildLoginCookieString(respCookies []*http.Cookie, jar *cookiejar.Jar, reqURL *url.URL) (string, error) {
	selected := make(map[string]string)
	allowed := make(map[string]bool, len(loginCookieNames))
	for _, n := range loginCookieNames {
		allowed[n] = true
	}
	if jar != nil && reqURL != nil {
		for _, u := range []*url.URL{
			reqURL,
			{Scheme: "https", Host: "bilibili.com", Path: "/"},
			{Scheme: "https", Host: "www.bilibili.com", Path: "/"},
		} {
			for _, ck := range jar.Cookies(u) {
				if allowed[ck.Name] && ck.Value != "" {
					selected[ck.Name] = ck.Value
				}
			}
		}
	}
	for _, ck := range respCookies {
		if allowed[ck.Name] && ck.Value != "" {
			selected[ck.Name] = ck.Value
		}
	}
	for _, reqName := range requiredLoginCookieNames {
		if selected[reqName] == "" {
			return "", errors.New("扫码成功，但登录 Cookie 不完整，请重新扫码")
		}
	}
	parts := make([]string, 0, len(selected))
	for _, n := range loginCookieNames {
		if v := selected[n]; v != "" {
			parts = append(parts, n+"="+v)
		}
	}
	return strings.Join(parts, "; "), nil
}

// RenderQRRGBA encodes content into a crisp QR code RGBA image locally with a 4-module white border.
func RenderQRRGBA(content string, targetSize int) (*image.RGBA, error) {
	if targetSize <= 0 {
		targetSize = 280
	}
	code, err := qr.Encode(content, qr.M)
	if err != nil {
		return nil, err
	}
	const border = 4
	modules := code.Size + border*2
	scale := targetSize / modules
	if scale < 1 {
		scale = 1
	}
	imgSize := modules * scale
	img := image.NewRGBA(image.Rect(0, 0, imgSize, imgSize))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	for y := range imgSize {
		my := y/scale - border
		for x := range imgSize {
			mx := x/scale - border
			if mx >= 0 && my >= 0 && mx < code.Size && my < code.Size && code.Black(mx, my) {
				img.SetRGBA(x, y, black)
			} else {
				img.SetRGBA(x, y, white)
			}
		}
	}
	return img, nil
}
