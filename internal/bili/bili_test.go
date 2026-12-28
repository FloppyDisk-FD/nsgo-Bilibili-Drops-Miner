package bili

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func httpJSON(status int, body string, cookies ...*http.Cookie) *http.Response {
	h := http.Header{"Content-Type": []string{"application/json"}}
	for _, ck := range cookies {
		h.Add("Set-Cookie", ck.String())
	}
	return &http.Response{
		StatusCode: status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestSanitizeURL(t *testing.T) {
	in := "https://live-trace.bilibili.com/xlive/data-interface/v1/x25Kn/X?s=sig123&benchmark=secret99&csrf=abc&SESSDATA=xyz; bili_jct=jct1&qrcode_key=qk"
	got := SanitizeURL(in)
	for _, leak := range []string{"sig123", "secret99", "abc", "xyz", "jct1", "qk"} {
		if strings.Contains(got, leak) {
			t.Fatalf("leaked %q in sanitized URL: %s", leak, got)
		}
	}
	if !strings.Contains(got, "benchmark=***") || !strings.Contains(got, "csrf=***") || !strings.Contains(got, "s=***") {
		t.Fatalf("expected redacted markers in %s", got)
	}
}

func TestWBISigning(t *testing.T) {
	imgKey := "7cd084941338484aae1ad9425b84077c"
	subKey := "4932caff0ff746eab6f01bf08b70ac45"
	mixin := GetMixinKey(imgKey, subKey)
	if len(mixin) != 32 {
		t.Fatalf("mixin length = %d, want 32", len(mixin))
	}
	encoded := EncodeQuery(map[string]string{"b": "hello world!", "a": "1"})
	if encoded != "a=1&b=hello%20world" {
		t.Fatalf("EncodeQuery = %q, want a=1&b=hello%%20world", encoded)
	}
	signed := SignWBIParams(map[string]string{"room_id": "23612045"}, imgKey, subKey, 1700000000)
	if signed["wts"] != "1700000000" || len(signed["w_rid"]) != 32 {
		t.Fatalf("unexpected signed params: %v", signed)
	}
}

func TestHMACRulesAndX25KnSignature(t *testing.T) {
	for rule := 0; rule <= 5; rule++ {
		out, err := HMACByRule([]byte("payload"), "key", rule)
		if err != nil || len(out) == 0 {
			t.Fatalf("rule %d failed: %v", rule, err)
		}
	}
	if _, err := HMACByRule([]byte("x"), "k", 99); err == nil {
		t.Fatal("expected error for unknown rule")
	}
	sig, err := BuildX25KnSignature("AUTO1", "uuid-1", 2, 86, 1, 23612045, 1700000000, 60, 1700000060000, "sec", []int{0, 1, 2, 5})
	if err != nil {
		t.Fatalf("BuildX25KnSignature: %v", err)
	}
	if len(sig) != 96 { // sha384 hex length
		t.Fatalf("expected sha384 hex len 96, got %d", len(sig))
	}
}

func TestTaskProgressParsingAndResolution(t *testing.T) {
	payload := map[string]any{
		"code": float64(0),
		"data": map[string]any{
			"list": []any{
				map[string]any{
					"task_id":   "parent-1",
					"task_name": "观看任务",
					"status":    float64(0),
					"check_points": []any{
						map[string]any{
							"sid":        "cp-1",
							"alias":      "15分钟",
							"status":     float64(0),
							"award_name": "原石",
							"count":      float64(30),
							"list": []any{
								map[string]any{"type": "watch_time", "cur_value": float64(15), "limit": float64(15)},
							},
						},
						map[string]any{
							"sid":    "cp-2",
							"alias":  "30分钟",
							"status": float64(6),
							"list": []any{
								map[string]any{"type": "watch_time", "cur_value": float64(20), "limit": float64(30)},
							},
						},
					},
				},
			},
		},
	}
	tasks, err := ParseTaskProgressPayload(payload)
	if err != nil {
		t.Fatalf("ParseTaskProgressPayload: %v", err)
	}
	if len(tasks) != 1 || tasks[0].LimitValue != 30 || tasks[0].CurValue != 20 {
		t.Fatalf("unexpected task: %+v", tasks)
	}
	if !tasks[0].CheckPoints[0].IsCompleted() {
		t.Fatal("expected cp-1 completed")
	}
	resolved := ResolveRewardTaskIDs([]string{"parent-1"}, tasks)
	want := []string{"cp-1", "cp-2"}
	if !reflect.DeepEqual(resolved, want) {
		t.Fatalf("ResolveRewardTaskIDs = %v, want %v", resolved, want)
	}
}

func TestExtractBiliLiveTaskGroupsAllShapes(t *testing.T) {
	// 1. Eva layerTree with tabs
	htmlTabs := `<script>window.__BILIACT_EVAPAGEDATA__ = {"layerTree":[{"type":"Component","name":"EvaTabs","props":{"activatedTabPanelId":"p2"},"slots":[{"children":[{"type":"Component","name":"EvaTabs.Panel","props":{"id":"p1","tabItem":{"tabItemProps":{"textContent":{"content":"Day 1"}}}},"slots":[{"children":[{"type":"Component","name":"EraTasklistPc","props":{"tasklist":[{"taskId":"a1"},{"taskId":"a2"}]}}]}]},{"type":"Component","name":"EvaTabs.Panel","props":{"id":"p2","tabItem":{"tabItemProps":{"textContent":{"content":"Day 2"}}}},"slots":[{"children":[{"type":"Component","name":"EraTasklistPc","props":{"tasklist":[{"taskId":"b1"}]}}]}]}]}]}]};</script>`
	g1 := ExtractBiliLiveTaskGroups(htmlTabs)
	if len(g1) != 2 || g1[0].Label != "Day 1" || !g1[1].Active || !reflect.DeepEqual(g1[1].TaskIDs, []string{"b1"}) {
		t.Fatalf("eva tabs mismatch: %+v", g1)
	}

	// 2. Flat Eva layerTree without tabs
	htmlFlat := `<script>window.__BILIACT_EVAPAGEDATA__ = {"layerTree":[{"type":"Component","name":"EraTasklistPc","props":{"tasklist":[{"taskId":"f1"},{"taskId":"f2"}]}}]};</script>`
	g2 := ExtractBiliLiveTaskGroups(htmlFlat)
	if len(g2) != 1 || !reflect.DeepEqual(g2[0].TaskIDs, []string{"f1", "f2"}) {
		t.Fatalf("eva flat mismatch: %+v", g2)
	}

	// 3. Legacy __initialState
	htmlLegacy := `<script>window.__initialState = {"EraTasklistPc":[{"tasklist":[{"taskId":"old1"}]}]};</script>`
	g3 := ExtractBiliLiveTaskGroups(htmlLegacy)
	if len(g3) != 1 || !reflect.DeepEqual(g3[0].TaskIDs, []string{"old1"}) {
		t.Fatalf("legacy mismatch: %+v", g3)
	}
}

func TestQRLoginAndRenderRGBA(t *testing.T) {
	img, err := RenderQRRGBA("https://passport.bilibili.com/h5-app/passport/login/scan?navhide=1", 280)
	if err != nil {
		t.Fatalf("RenderQRRGBA: %v", err)
	}
	if img.Bounds().Dx() < 100 || img.Bounds().Dx() != img.Bounds().Dy() {
		t.Fatalf("unexpected QR bounds: %v", img.Bounds())
	}

	client := NewQRLoginClient(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/x/passport-login/web/qrcode/generate":
			return httpJSON(200, `{"code":0,"data":{"url":"https://passport.bilibili.com/scan","qrcode_key":"qk123"}}`), nil
		case "/x/passport-login/web/qrcode/poll":
			return httpJSON(200, `{"code":0,"data":{"code":0}}`,
				&http.Cookie{Name: "SESSDATA", Value: "s1"},
				&http.Cookie{Name: "bili_jct", Value: "j1"},
				&http.Cookie{Name: "DedeUserID", Value: "42"},
			), nil
		default:
			return httpJSON(404, `{}`), nil
		}
	}))
	ch, err := client.Generate(context.Background())
	if err != nil || ch.Key != "qk123" {
		t.Fatalf("Generate = (%+v, %v)", ch, err)
	}
	res, err := client.Poll(context.Background(), ch.Key)
	if err != nil || res.Status != QRStatusSuccess {
		t.Fatalf("Poll = (%+v, %v)", res, err)
	}
	if !strings.Contains(res.Cookie, "SESSDATA=s1") || !strings.Contains(res.Cookie, "bili_jct=j1") || !strings.Contains(res.Cookie, "DedeUserID=42") {
		t.Fatalf("unexpected cookie: %s", res.Cookie)
	}
}

func TestRewardsMissingStatusAndClaim(t *testing.T) {
	info, err := ParseMissionRewardInfo(map[string]any{
		"code": float64(0),
		"data": map[string]any{"task_id": "t1"},
	}, "t1")
	if err != nil {
		t.Fatalf("ParseMissionRewardInfo: %v", err)
	}
	if info.Status != -1 || info.IsClaimable() {
		t.Fatalf("expected status=-1 and not claimable, got %+v", info)
	}

	origDelay := missionRetryDelays
	origInterval := rewardClaimInterval
	missionRetryDelays = []time.Duration{0, 0}
	rewardClaimInterval = 0
	defer func() {
		missionRetryDelays = origDelay
		rewardClaimInterval = origInterval
	}()

	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/x/web-interface/nav":
			return httpJSON(200, `{"code":0,"data":{"isLogin":true,"mid":1,"uname":"Ada","wbi_img":{"img_url":"https://i0.hdslb.com/bfs/wbi/7cd084941338484aae1ad9425b84077c.png","sub_url":"https://i0.hdslb.com/bfs/wbi/4932caff0ff746eab6f01bf08b70ac45.png"}}}`), nil
		case "/x/task/totalv2":
			return httpJSON(200, `{"code":0,"data":{"list":[{"task_id":"t1","task_name":"Task 1","status":0,"indicators":[{"type":"watch_time","cur_value":15,"limit":15}]}]}}`), nil
		case "/x/activity_components/mission/info":
			return httpJSON(200, `{"code":0,"data":{"task_id":"t1","task_name":"Task 1","status":0,"act_id":"a1","act_name":"Act","reward_info":{"award_name":"Gem"}}}`), nil
		case "/x/activity_components/mission/receive":
			return httpJSON(200, `{"code":0,"message":"0"}`), nil
		default:
			return httpJSON(404, `{}`), nil
		}
	})}
	c := NewClient("SESSDATA=s; bili_jct=j; DedeUserID=1", httpClient)
	results := c.ReceiveAllMissionRewards(context.Background(), []string{"t1"})
	if len(results) != 1 || !results[0].Success || results[0].Skipped || results[0].RewardName != "Gem" {
		t.Fatalf("unexpected claim results: %+v", results)
	}
}
