package bili

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"net/http"
	"strconv"
	"strings"
)

// x25KnSigPayload keeps the exact JSON key order expected by Bilibili's x25Kn signature verifier.
type x25KnSigPayload struct {
	Platform string `json:"platform"`
	ParentID int    `json:"parent_id"`
	AreaID   int    `json:"area_id"`
	SeqID    int    `json:"seq_id"`
	RoomID   int    `json:"room_id"`
	BUVID    string `json:"buvid"`
	UUID     string `json:"uuid"`
	ETS      int64  `json:"ets"`
	Time     int    `json:"time"`
	TS       int64  `json:"ts"`
}

// HMACByRule hashes data with secretKey using Bilibili's secret_rule algorithm code (0–5).
func HMACByRule(data []byte, secretKey string, rule int) ([]byte, error) {
	var fn func() hash.Hash
	switch rule {
	case 0:
		fn = md5.New
	case 1:
		fn = sha1.New
	case 2:
		fn = sha256.New
	case 3:
		fn = sha256.New224
	case 4:
		fn = sha512.New
	case 5:
		fn = sha512.New384
	default:
		return nil, fmt.Errorf("不支持的 secret_rule: %d", rule)
	}
	mac := hmac.New(fn, []byte(secretKey))
	mac.Write(data)
	return []byte(hex.EncodeToString(mac.Sum(nil))), nil
}

// BuildX25KnSignature computes the chained HMAC signature for an x25Kn/X heartbeat.
func BuildX25KnSignature(
	liveBUVID, liveUUID string,
	parentAreaID, areaID, seqID, roomID int,
	ets int64,
	duration int,
	tsMS int64,
	secretKey string,
	secretRule []int,
) (string, error) {
	current, err := json.Marshal(x25KnSigPayload{
		Platform: "web",
		ParentID: parentAreaID,
		AreaID:   areaID,
		SeqID:    seqID,
		RoomID:   roomID,
		BUVID:    liveBUVID,
		UUID:     liveUUID,
		ETS:      ets,
		Time:     duration,
		TS:       tsMS,
	})
	if err != nil {
		return "", err
	}
	for _, rule := range secretRule {
		current, err = HMACByRule(current, secretKey, rule)
		if err != nil {
			return "", err
		}
	}
	return string(current), nil
}

func compactJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func parseSecretRule(raw any) []int {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]int, 0, len(arr))
	for _, item := range arr {
		out = append(out, int(toInt64(item)))
	}
	return out
}

// LiveTraceEnter initializes an x25Kn heartbeat session via /xlive/data-interface/v1/x25Kn/E.
func (c *Client) LiveTraceEnter(ctx context.Context, roomID int) (LiveTraceSession, error) {
	csrf := c.BiliJCT()
	if csrf == "" {
		return LiveTraceSession{}, errors.New("cookie 缺少 bili_jct，无法初始化 x25Kn 心跳")
	}
	room, err := c.GetLiveRoomInfo(ctx, roomID)
	if err != nil {
		return LiveTraceSession{}, err
	}
	if room.LiveStatus != 1 {
		c.warnf("room=%d 当前状态非开播 live_status=%d，计时可能不会增长", room.RoomID, room.LiveStatus)
	}
	params := map[string]string{
		"id":           compactJSON([]int{room.ParentAreaID, room.AreaID, 0, room.RoomID}),
		"device":       compactJSON([]string{c.liveBUVID, c.liveUUID}),
		"ruid":         strconv.FormatInt(room.RUID, 10),
		"ts":           strconv.FormatInt(c.nowFunc().UnixMilli(), 10),
		"is_patch":     "0",
		"heart_beat":   "[]",
		"ua":           c.userAgent,
		"web_location": "444.8",
		"csrf":         csrf,
	}
	payload, err := c.SignedJSON(
		ctx,
		http.MethodPost,
		"https://live-trace.bilibili.com/xlive/data-interface/v1/x25Kn/E",
		params,
		c.liveHeaders(room.RoomID, true),
		"",
		nil,
	)
	if err != nil {
		return LiveTraceSession{}, err
	}
	if toInt64(payload["code"]) != 0 {
		return LiveTraceSession{}, fmt.Errorf("x25Kn/E 失败 room_id=%d: %v", room.RoomID, payload["message"])
	}
	data, _ := payload["data"].(map[string]any)
	hbInterval := int(toInt64(data["heartbeat_interval"]))
	if hbInterval <= 0 {
		hbInterval = 60
	}
	ets := toInt64(data["timestamp"])
	secretKey, _ := data["secret_key"].(string)
	secretRule := parseSecretRule(data["secret_rule"])
	if secretKey == "" || len(secretRule) == 0 {
		return LiveTraceSession{}, fmt.Errorf("x25Kn/E 返回缺少签名参数 room_id=%d", room.RoomID)
	}
	if ets <= 0 {
		return LiveTraceSession{}, fmt.Errorf("x25Kn/E 返回 timestamp 无效 room_id=%d", room.RoomID)
	}
	return LiveTraceSession{
		RoomID:            room.RoomID,
		RUID:              room.RUID,
		ParentAreaID:      room.ParentAreaID,
		AreaID:            room.AreaID,
		SeqID:             0,
		ETS:               ets,
		HeartbeatInterval: hbInterval,
		SecretKey:         secretKey,
		SecretRule:        secretRule,
	}, nil
}

// LiveTraceHeartbeat sends one x25Kn/X heartbeat and returns the updated session.
func (c *Client) LiveTraceHeartbeat(ctx context.Context, session LiveTraceSession) (LiveTraceSession, error) {
	csrf := c.BiliJCT()
	if csrf == "" {
		return session, errors.New("cookie 缺少 bili_jct，无法发送 x25Kn/X")
	}
	if session.SecretKey == "" || len(session.SecretRule) == 0 {
		return session, errors.New("x25Kn 会话缺少 secret_key/secret_rule")
	}
	nextSeq := session.SeqID + 1
	expectedInterval := session.HeartbeatInterval
	if expectedInterval < 1 {
		expectedInterval = 1
	}
	durationUsed := expectedInterval
	tsMS := c.nowFunc().UnixMilli()
	elapsed := int(tsMS/1000 - session.ETS)
	if elapsed < 1 {
		elapsed = 1
	}
	sig, err := BuildX25KnSignature(
		c.liveBUVID, c.liveUUID,
		session.ParentAreaID, session.AreaID, nextSeq, session.RoomID,
		session.ETS, durationUsed, tsMS,
		session.SecretKey, session.SecretRule,
	)
	if err != nil {
		return session, err
	}
	params := map[string]string{
		"s":            sig,
		"id":           compactJSON([]int{session.ParentAreaID, session.AreaID, nextSeq, session.RoomID}),
		"device":       compactJSON([]string{c.liveBUVID, c.liveUUID}),
		"ruid":         strconv.FormatInt(session.RUID, 10),
		"ets":          strconv.FormatInt(session.ETS, 10),
		"benchmark":    session.SecretKey,
		"time":         strconv.Itoa(durationUsed),
		"ts":           strconv.FormatInt(tsMS, 10),
		"trackid":      "-99998",
		"ua":           c.userAgent,
		"web_location": "444.8",
		"csrf":         csrf,
	}
	payload, err := c.SignedJSON(
		ctx,
		http.MethodPost,
		"https://live-trace.bilibili.com/xlive/data-interface/v1/x25Kn/X",
		params,
		c.liveHeaders(session.RoomID, true),
		"",
		nil,
	)
	if err != nil {
		return session, err
	}
	if toInt64(payload["code"]) != 0 {
		return session, fmt.Errorf(
			"x25Kn/X 失败 room_id=%d: %v (duration=%d, expected=%d, elapsed=%d)",
			session.RoomID, payload["message"], durationUsed, expectedInterval, elapsed,
		)
	}
	data, _ := payload["data"].(map[string]any)
	hbInterval := int(toInt64(data["heartbeat_interval"]))
	if hbInterval <= 0 {
		hbInterval = session.HeartbeatInterval
	}
	if hbInterval <= 0 {
		hbInterval = 60
	}
	session.SeqID = nextSeq
	if ts := toInt64(data["timestamp"]); ts > 0 {
		session.ETS = ts
	}
	session.HeartbeatInterval = hbInterval
	if nextKey, ok := data["secret_key"].(string); ok && strings.TrimSpace(nextKey) != "" {
		session.SecretKey = strings.TrimSpace(nextKey)
	}
	if nextRule := parseSecretRule(data["secret_rule"]); len(nextRule) > 0 {
		session.SecretRule = nextRule
	}
	return session, nil
}
