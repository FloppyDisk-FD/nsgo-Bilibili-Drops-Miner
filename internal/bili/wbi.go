package bili

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// WBIMixinKeyEncTab is the 64-entry permutation table used by Bilibili WBI signing.
var WBIMixinKeyEncTab = [64]int{
	46, 47, 18, 2, 53, 8, 23, 32, 15, 50, 10, 31, 58, 3, 45, 35,
	27, 43, 5, 49, 33, 9, 42, 19, 29, 28, 14, 39, 12, 38, 41, 13,
	37, 48, 7, 16, 24, 55, 40, 61, 26, 17, 0, 1, 60, 51, 30, 4,
	22, 25, 54, 21, 56, 59, 6, 63, 57, 62, 11, 36, 20, 34, 44, 52,
}

// GetMixinKey derives the 32-byte WBI mixin key from imgKey and subKey.
func GetMixinKey(imgKey, subKey string) string {
	raw := imgKey + subKey
	var b strings.Builder
	b.Grow(32)
	for _, idx := range WBIMixinKeyEncTab {
		if idx < len(raw) {
			b.WriteByte(raw[idx])
		}
		if b.Len() == 32 {
			break
		}
	}
	return b.String()
}

// filterWBIValue strips characters forbidden by Bilibili WBI signing: !'()*
func filterWBIValue(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := range len(s) {
		ch := s[i]
		switch ch {
		case '!', '\'', '(', ')', '*':
			continue
		default:
			b.WriteByte(ch)
		}
	}
	return b.String()
}

// rfc3986Quote encodes every byte except unreserved characters (A-Z, a-z, 0-9, -, _, ., ~).
// Unlike url.Values.Encode, spaces are encoded as %20 instead of +.
func rfc3986Quote(s string) string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(s))
	for i := range len(s) {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hexDigits[c>>4])
			b.WriteByte(hexDigits[c&0x0F])
		}
	}
	return b.String()
}

// EncodeQuery sorts params by key ascending, strips !'()* from values, and RFC3986-encodes them.
func EncodeQuery(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		val := filterWBIValue(params[k])
		parts = append(parts, rfc3986Quote(k)+"="+rfc3986Quote(val))
	}
	return strings.Join(parts, "&")
}

// ParseWBIKeysFromNav extracts imgKey and subKey from /x/web-interface/nav payload.
func ParseWBIKeysFromNav(payload map[string]any) (string, string, error) {
	data, _ := payload["data"].(map[string]any)
	wbiImg, _ := data["wbi_img"].(map[string]any)
	imgURL, _ := wbiImg["img_url"].(string)
	subURL, _ := wbiImg["sub_url"].(string)
	if imgURL == "" || subURL == "" {
		return "", "", errors.New("nav 返回缺少 wbi_img")
	}
	imgKey := extractWBIKey(imgURL)
	subKey := extractWBIKey(subURL)
	if imgKey == "" || subKey == "" {
		return "", "", errors.New("wbi key 解析失败")
	}
	return imgKey, subKey, nil
}

func extractWBIKey(u string) string {
	if idx := strings.LastIndexByte(u, '/'); idx >= 0 {
		u = u[idx+1:]
	}
	if dot := strings.IndexByte(u, '.'); dot >= 0 {
		u = u[:dot]
	}
	return u
}

// SignWBIParams adds wts and w_rid to a copy of params using WBI signing.
func SignWBIParams(params map[string]string, imgKey, subKey string, timestamp int64) map[string]string {
	mixinKey := GetMixinKey(imgKey, subKey)
	signed := make(map[string]string, len(params)+2)
	for k, v := range params {
		signed[k] = v
	}
	signed["wts"] = strconv.FormatInt(timestamp, 10)
	query := EncodeQuery(signed)
	sum := md5.Sum([]byte(query + mixinKey))
	signed["w_rid"] = hex.EncodeToString(sum[:])
	return signed
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case nil:
		return 0
	case int:
		return int64(n)
	case int64:
		return n
	case float64:
		return int64(n)
	case string:
		var f float64
		if _, err := fmt.Sscanf(strings.TrimSpace(n), "%f", &f); err == nil {
			return int64(f)
		}
		return 0
	default:
		return 0
	}
}
