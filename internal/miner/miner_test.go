package miner

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/bili"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/config"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func httpJSON(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestMinerStartStopAndWatchdog(t *testing.T) {
	var navCalls atomic.Int32
	var entryCalls atomic.Int32
	var enterCalls atomic.Int32
	var invalidNotified atomic.Bool

	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/x/web-interface/nav":
			n := navCalls.Add(1)
			// First call (startup) + WBI fetch succeed; watchdog call logs out.
			if n >= 3 {
				return httpJSON(200, `{"code":-101,"data":{"isLogin":false}}`), nil
			}
			return httpJSON(200, `{"code":0,"data":{"isLogin":true,"mid":100,"uname":"Tester","wbi_img":{"img_url":"https://i0.hdslb.com/bfs/wbi/7cd084941338484aae1ad9425b84077c.png","sub_url":"https://i0.hdslb.com/bfs/wbi/4932caff0ff746eab6f01bf08b70ac45.png"}}}`), nil
		case "/xlive/web-room/v1/index/roomEntryAction":
			entryCalls.Add(1)
			return httpJSON(200, `{"code":0}`), nil
		case "/xlive/web-room/v1/index/getInfoByRoom":
			return httpJSON(200, `{"code":0,"data":{"room_info":{"room_id":23612045,"uid":99,"parent_area_id":2,"area_id":86,"live_status":1}}}`), nil
		case "/xlive/data-interface/v1/x25Kn/E":
			enterCalls.Add(1)
			return httpJSON(200, `{"code":0,"data":{"heartbeat_interval":60,"timestamp":1700000000,"secret_key":"abc","secret_rule":[0,1]}}`), nil
		default:
			return httpJSON(200, `{"code":0,"data":{}}`), nil
		}
	})}

	cfg := config.MinerConfig{
		Cookie:                   "SESSDATA=s; bili_jct=j; DedeUserID=100",
		RoomIDs:                  []int{23612045},
		ThreadCount:              2,
		ReconnectDelaySeconds:    5,
		TaskQueryIntervalSeconds: 30,
	}
	m := New(cfg, Options{
		HTTPClient:            client,
		StaggerDelay:          -1,
		LoginWatchdogInterval: 80 * time.Millisecond,
		OnLoginInvalidated:    func(string) { invalidNotified.Store(true) },
	})
	if err := m.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !m.LoginInvalidated() || !invalidNotified.Load() {
		t.Fatal("expected watchdog to invalidate login and stop miner")
	}
	if entryCalls.Load() == 0 || enterCalls.Load() == 0 {
		t.Fatalf("expected room entry/enter calls, got entry=%d enter=%d", entryCalls.Load(), enterCalls.Load())
	}
}

func TestPresenterFormatting(t *testing.T) {
	if got := FormatSecondsZH(3665); got != "1小时01分05秒" {
		t.Fatalf("FormatSecondsZH(3665) = %q", got)
	}
	wt := FormatLiveWatchTimeProgress([]bili.LiveWatchTime{{RoomID: 101, WatchTime: 185, RUsername: "主播A"}}, map[int]int64{101: 60})
	if !strings.Contains(wt, "2分05秒") || !strings.Contains(wt, "主播A") {
		t.Fatalf("unexpected watch time string: %s", wt)
	}
	text := FormatTaskProgress([]bili.TaskProgress{
		{TaskID: "id0001", TaskName: "看直播15分钟", CurValue: 15, LimitValue: 15, Status: 0},
		{TaskID: "id0002", TaskName: "看直播30分钟", CurValue: 15, LimitValue: 30, Status: 0},
	})
	if !strings.Contains(text, "看直播 (当前: 15 分钟)") || !strings.Contains(text, "✔ 完成") {
		t.Fatalf("unexpected formatted tasks:\n%s", text)
	}
	comp, claimed, inc := ClassifyAutoClaimTaskIDs([]bili.TaskProgress{
		{TaskID: "p1", CheckPoints: []bili.TaskCheckpointProgress{
			{SID: "s1", CurValue: 10, LimitValue: 10, Status: 0},
			{SID: "s2", CurValue: 10, LimitValue: 10, Status: 6},
			{SID: "s3", CurValue: 5, LimitValue: 10, Status: 0},
		}},
	})
	if _, ok := comp["s1"]; !ok {
		t.Fatalf("expected s1 completed: %v", comp)
	}
	if _, ok := claimed["s2"]; !ok {
		t.Fatalf("expected s2 claimed: %v", claimed)
	}
	if _, ok := inc["s3"]; !ok {
		t.Fatalf("expected s3 incomplete: %v", inc)
	}
}
