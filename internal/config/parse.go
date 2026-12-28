package config

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	cookiePattern   = regexp.MustCompile(`\s*([^=;\s]+)\s*=\s*([^;]*)`)
	taskIDsParamRe  = regexp.MustCompile(`(?:^|[?&])task_ids=([^&]+)`)
	liveRoomURLRes  = []*regexp.Regexp{
		regexp.MustCompile(`https?://live\.bilibili\.com/blanc/(\d+)`),
		regexp.MustCompile(`https?://live\.bilibili\.com/(\d+)`),
		regexp.MustCompile(`live\.bilibili\.com/blanc/(\d+)`),
		regexp.MustCompile(`live\.bilibili\.com/(\d+)`),
	}
)

func trimSpace(s string) string {
	return strings.TrimSpace(s)
}

// ParseRoomIDs parses comma- or newline-separated positive room IDs.
func ParseRoomIDs(raw string) ([]int, error) {
	normalized := strings.ReplaceAll(raw, "\r\n", ",")
	normalized = strings.ReplaceAll(normalized, "\n", ",")
	parts := strings.Split(normalized, ",")
	ids := make([]int, 0, len(parts))
	for _, tok := range parts {
		cleaned := strings.TrimSpace(tok)
		if cleaned == "" {
			continue
		}
		if !isAllASCII(cleaned) {
			return nil, fmt.Errorf("房间号格式错误: %s", cleaned)
		}
		id, err := strconv.Atoi(cleaned)
		if err != nil {
			return nil, fmt.Errorf("房间号格式错误: %s", cleaned)
		}
		if id <= 0 {
			return nil, fmt.Errorf("房间号必须大于 0: %s", cleaned)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func isAllASCII(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// ParseTaskIDs extracts task IDs from a comma/newline list or pasted API URL containing task_ids=...
func ParseTaskIDs(raw string) []string {
	if m := taskIDsParamRe.FindStringSubmatch(raw); len(m) == 2 {
		raw = m[1]
	}
	normalized := strings.ReplaceAll(raw, "\r\n", ",")
	normalized = strings.ReplaceAll(normalized, "\n", ",")
	parts := strings.Split(normalized, ",")
	ids := make([]string, 0, len(parts))
	for _, tok := range parts {
		cleaned := strings.TrimSpace(tok)
		if cleaned == "" {
			continue
		}
		if amp := strings.IndexByte(cleaned, '&'); amp >= 0 {
			cleaned = strings.TrimSpace(cleaned[:amp])
		}
		if cleaned != "" {
			ids = append(ids, cleaned)
		}
	}
	return ids
}

// ParseNotifyURLs splits comma- or newline-separated notification URLs without stripping '&'.
func ParseNotifyURLs(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", ",")
	normalized = strings.ReplaceAll(normalized, "\n", ",")
	parts := strings.Split(normalized, ",")
	urls := make([]string, 0, len(parts))
	for _, tok := range parts {
		if cleaned := strings.TrimSpace(tok); cleaned != "" {
			urls = append(urls, cleaned)
		}
	}
	return urls
}

// ParseCookie parses a Cookie header string into a key-value map.
func ParseCookie(cookieText string) map[string]string {
	m := make(map[string]string)
	for _, match := range cookiePattern.FindAllStringSubmatch(cookieText, -1) {
		if len(match) == 3 {
			m[match[1]] = match[2]
		}
	}
	return m
}

// GetCookieValue returns a single cookie value by name.
func GetCookieValue(cookieText, key string) string {
	return ParseCookie(cookieText)[key]
}

// JoinCookie serializes a cookie map into a standard Cookie header string.
func JoinCookie(cookieMap map[string]string) string {
	if len(cookieMap) == 0 {
		return ""
	}
	parts := make([]string, 0, len(cookieMap))
	for k, v := range cookieMap {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, "; ")
}

// ExtractRoomIDFromLiveURL extracts a positive Bilibili live room ID from a URL string.
func ExtractRoomIDFromLiveURL(text string) (int, bool) {
	if text == "" {
		return 0, false
	}
	for _, re := range liveRoomURLRes {
		if m := re.FindStringSubmatch(text); len(m) == 2 {
			id, err := strconv.Atoi(m[1])
			if err == nil && id > 0 {
				return id, true
			}
		}
	}
	return 0, false
}

// FormatRoomIDs formats room IDs as a comma-separated string.
func FormatRoomIDs(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return strings.Join(parts, ",")
}
