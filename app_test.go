package main

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func testHTTPClient(routes map[string]nsgotest.HTTPHandler) *http.Client {
	return &http.Client{Transport: nsgotest.NewHTTPTransport(routes)}
}

func okJSON(body string, cookies ...*http.Cookie) (nsgotest.HTTPResponse, error) {
	h := http.Header{"Content-Type": []string{"application/json"}}
	for _, ck := range cookies {
		h.Add("Set-Cookie", ck.String())
	}
	return nsgotest.HTTPResponse{Status: 200, Header: h, Body: []byte(body)}, nil
}

func startTestApp(t *testing.T, client *http.Client, extra ...nsgotest.Option) (*nsgotest.App, *AppState) {
	t.Helper()
	var st *AppState
	opts := []nsgotest.Option{
		nsgotest.Size(1080, 760),
		nsgotest.Idiom(core.IdiomDesktop),
	}
	opts = append(opts, extra...)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		st = NewAppState(cx, AppOptions{
			HTTPClient:            client,
			AccountDebounce:       20 * time.Millisecond,
			AccountRecheck:        time.Hour,
			LiveWatchInterval:     time.Hour,
			QRPollInterval:        30 * time.Millisecond,
			QRMaxDuration:         5 * time.Second,
			StaggerDelay:          -1,
			LoginWatchdogInterval: time.Hour,
			DisableSecrets:        true,
		})
		return st.Root(cx)
	}, opts...)
	return app, st
}

func TestInitialRenderAndAccountValidation(t *testing.T) {
	var navHits atomic.Int32
	client := testHTTPClient(map[string]nsgotest.HTTPHandler{
		"GET https://api.bilibili.com/x/web-interface/nav*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			navHits.Add(1)
			if strings.Contains(r.Header.Get("Cookie"), "BAD") {
				return okJSON(`{"code":-101,"data":{"isLogin":false}}`)
			}
			return okJSON(`{"code":0,"data":{"isLogin":true,"mid":12345,"uname":"TestUser","wbi_img":{"img_url":"https://i0.hdslb.com/bfs/wbi/7cd084941338484aae1ad9425b84077c.png","sub_url":"https://i0.hdslb.com/bfs/wbi/4932caff0ff746eab6f01bf08b70ac45.png"}}}`)
		},
	})
	app, _ := startTestApp(t, client)

	if !app.Exists("id:cookie-input") {
		t.Fatal("missing cookie input")
	}

	app.Type("id:cookie-input", "SESSDATA=GOOD; bili_jct=jct; DedeUserID=12345")
	app.Advance(50 * time.Millisecond)
	app.WaitUntil(3*time.Second, func() bool {
		return app.Exists("text:TestUser")
	})

	app.Clear("id:cookie-input")
	app.Type("id:cookie-input", "SESSDATA=BAD; bili_jct=jct; DedeUserID=1")
	app.Advance(50 * time.Millisecond)
	app.WaitUntil(3*time.Second, func() bool {
		return app.Exists("text:失效") || app.Exists("text:invalid")
	})
	if navHits.Load() < 2 {
		t.Fatalf("expected >= 2 nav checks, got %d", navHits.Load())
	}
}

func TestStartStopAndTaskRefresh(t *testing.T) {
	client := testHTTPClient(map[string]nsgotest.HTTPHandler{
		"GET https://api.bilibili.com/x/web-interface/nav*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"isLogin":true,"mid":100,"uname":"Miner","wbi_img":{"img_url":"https://i0.hdslb.com/bfs/wbi/7cd084941338484aae1ad9425b84077c.png","sub_url":"https://i0.hdslb.com/bfs/wbi/4932caff0ff746eab6f01bf08b70ac45.png"}}}`)
		},
		"GET https://api.live.bilibili.com/room/v1/Room/get_info*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"uid":888,"title":"Live"}}`)
		},
		"GET https://api.live.bilibili.com/xlive/general-interface/v1/guard/GuardActive*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"watch_time":120,"rusername":"HostA"}}`)
		},
		"POST https://api.live.bilibili.com/xlive/web-room/v1/index/roomEntryAction*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0}`)
		},
		"GET https://api.live.bilibili.com/xlive/web-room/v1/index/getInfoByRoom*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"room_info":{"room_id":23612045,"uid":888,"parent_area_id":2,"area_id":86,"live_status":1}}}`)
		},
		"POST https://live-trace.bilibili.com/xlive/data-interface/v1/x25Kn/E*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"heartbeat_interval":60,"timestamp":1700000000,"secret_key":"sec","secret_rule":[0,1]}}`)
		},
		"GET https://api.bilibili.com/x/task/totalv2*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"list":[{"task_id":"t1","task_name":"Watch 30m","status":0,"indicators":[{"type":"watch_time","cur_value":15,"limit":30}]}]}}`)
		},
	})
	app, _ := startTestApp(t, client)

	app.Type("id:cookie-input", "SESSDATA=ok; bili_jct=j; DedeUserID=100")
	app.Type("id:task-ids-input", "t1")
	app.Advance(50 * time.Millisecond)
	app.WaitUntil(3*time.Second, func() bool {
		return app.Exists("text:Miner")
	})

	app.Press("id:start-btn")
	app.WaitUntil(3*time.Second, func() bool {
		return app.Exists("id:run-status-badge")
	})
	app.WaitUntil(3*time.Second, func() bool {
		return app.Exists("text:Watch 30m")
	})
	app.WaitUntil(3*time.Second, func() bool {
		return app.Exists("id:live-watch-time")
	})

	app.Press("id:stop-btn")
	app.WaitUntil(3*time.Second, func() bool {
		return !app.Exists("id:run-status-badge")
	})
}

func TestMode1TaskDiscoveryAndGroupPicker(t *testing.T) {
	pageHTML := `<html><script>window.__BILIACT_EVAPAGEDATA__ = {"layerTree":[{"type":"Component","name":"EvaTabs","props":{"activatedTabPanelId":"p2"},"slots":[{"children":[{"type":"Component","name":"EvaTabs.Panel","props":{"id":"p1","tabItem":{"tabItemProps":{"textContent":{"content":"Day1"}}}},"slots":[{"children":[{"type":"Component","name":"EraTasklistPc","props":{"tasklist":[{"taskId":"d1a"},{"taskId":"d1b"}]}}]}]},{"type":"Component","name":"EvaTabs.Panel","props":{"id":"p2","tabItem":{"tabItemProps":{"textContent":{"content":"Day2"}}}},"slots":[{"children":[{"type":"Component","name":"EraTasklistPc","props":{"tasklist":[{"taskId":"d2a"}]}}]}]}]}]}]};</script></html>`
	client := testHTTPClient(map[string]nsgotest.HTTPHandler{
		"GET https://live.bilibili.com/23612045*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return nsgotest.HTTPResponse{
				Status: 200,
				Header: http.Header{"Content-Type": []string{"text/html"}},
				Body:   []byte(pageHTML),
			}, nil
		},
	})
	app, st := startTestApp(t, client)

	app.Press("id:task-mode1-btn")
	app.WaitFor("id:group-picker-dialog", 3*time.Second)
	app.Press("id:group-confirm-btn")
	app.WaitForGone("id:group-picker-dialog", 3*time.Second)

	var got string
	app.Post(func() { got = st.taskIDsText.GetUntracked() })
	app.Settle()
	if got != "d2a" {
		t.Fatalf("expected active group task ID d2a, got %q", got)
	}
}

func TestQRLoginDialogFillsCookie(t *testing.T) {
	client := testHTTPClient(map[string]nsgotest.HTTPHandler{
		"GET https://passport.bilibili.com/x/passport-login/web/qrcode/generate*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"url":"https://passport.bilibili.com/h5-app/passport/login/scan?key=1","qrcode_key":"qk1"}}`)
		},
		"GET https://passport.bilibili.com/x/passport-login/web/qrcode/poll*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"code":0}}`,
				&http.Cookie{Name: "SESSDATA", Value: "qrS"},
				&http.Cookie{Name: "bili_jct", Value: "qrJ"},
				&http.Cookie{Name: "DedeUserID", Value: "77"},
			)
		},
		"GET https://api.bilibili.com/x/web-interface/nav*": func(r *http.Request) (nsgotest.HTTPResponse, error) {
			return okJSON(`{"code":0,"data":{"isLogin":true,"mid":77,"uname":"QRUser"}}`)
		},
	})
	app, st := startTestApp(t, client)

	app.Press("id:qr-login-btn")
	app.WaitFor("id:qr-image", 3*time.Second)
	app.WaitForGone("id:qr-dialog", 3*time.Second)

	var ck string
	app.Post(func() { ck = st.cookie.GetUntracked() })
	app.Settle()
	if !strings.Contains(ck, "SESSDATA=qrS") || !strings.Contains(ck, "bili_jct=qrJ") {
		t.Fatalf("expected filled cookie from QR login, got %q", ck)
	}
}

func TestPlatformNativeComponents(t *testing.T) {
	t.Run("iOS_SinglePage_And_UISwitch", func(t *testing.T) {
		app, st := startTestApp(t, testHTTPClient(nil),
			nsgotest.Size(390, 844),
			nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}),
		)
		if app.Exists("id:tab-bar") {
			t.Fatal("expected single-page layout without tab bar")
		}
		v := app.FindMounted("id:verbose-switch")
		if v == nil || v.Kind != nsgotest.KindNative {
			t.Fatalf("expected iOS UISwitch (KindNative), got %v", v)
		}
		app.Emit("id:verbose-switch", "change", true)
		var on bool
		app.Post(func() { on = st.verbose.GetUntracked() })
		app.Settle()
		if !on {
			t.Fatal("expected verbose switch to turn on")
		}
	})

	t.Run("Android_MD3Expressive_SinglePage_And_Material3Switch", func(t *testing.T) {
		app, st := startTestApp(t, testHTTPClient(nil),
			nsgotest.Size(390, 844),
			nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}),
		)
		if !app.Exists("id:md3e-shell") {
			t.Fatal("expected Android MD3 Expressive shell")
		}
		if app.Exists("id:tab-bar") {
			t.Fatal("expected single-page layout without bottom tab bar")
		}
		v := app.FindMounted("id:auto-claim-switch")
		if v == nil || v.Kind != nsgotest.KindNative {
			t.Fatalf("expected Android Material 3 Switch (KindNative), got %v", v)
		}
		app.Emit("id:auto-claim-switch", "change", true)
		var on bool
		app.Post(func() { on = st.autoClaimRewards.GetUntracked() })
		app.Settle()
		if !on {
			t.Fatal("expected auto-claim switch to turn on")
		}
	})

	t.Run("Android_MD3Expressive_ReduceMotion", func(t *testing.T) {
		app, _ := startTestApp(t, testHTTPClient(nil),
			nsgotest.Size(390, 844),
			nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, ReduceMotion: true}),
		)
		if !app.Exists("id:md3e-shell") || !app.Exists("id:start-btn") {
			t.Fatal("expected Android MD3E single-page shell under ReduceMotion")
		}
	})

	t.Run("macOS_SinglePage_And_NSSwitch", func(t *testing.T) {
		app, st := startTestApp(t, testHTTPClient(nil),
			nsgotest.Size(1080, 760),
			nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}),
		)
		v := app.FindMounted("id:verbose-switch")
		if v == nil || v.Kind != nsgotest.KindNative {
			t.Fatalf("expected macOS NSSwitch (KindNative), got %v", v)
		}
		app.Emit("id:verbose-switch", "change", true)
		var on bool
		app.Post(func() { on = st.verbose.GetUntracked() })
		app.Settle()
		if !on {
			t.Fatal("expected macOS NSSwitch to turn on")
		}
	})

	t.Run("Windows_WinUI3_SinglePage_And_ToggleSwitch", func(t *testing.T) {
		app, st := startTestApp(t, testHTTPClient(nil),
			nsgotest.Size(1080, 760),
			nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}),
		)
		if !app.Exists("id:winui-shell") || !app.Exists("id:winui-command-bar") {
			t.Fatal("expected WinUI 3 single-page shell and top command bar")
		}
		if app.Exists("id:winui-nav-pane") {
			t.Fatal("expected no sidebar navigation pane")
		}
		if !app.Exists("id:cookie-input") || !app.Exists("id:claim-rewards-btn") || !app.Exists("id:verbose-switch") {
			t.Fatal("expected account, tasks, and settings controls on the single page")
		}
		app.Press("id:verbose-switch")
		var on bool
		app.Post(func() { on = st.verbose.GetUntracked() })
		app.Settle()
		if !on {
			t.Fatal("expected WinUI 3 ToggleSwitch to turn on")
		}
	})

	t.Run("Linux_GNOME_Libadwaita_SinglePage_And_Switch", func(t *testing.T) {
		app, st := startTestApp(t, testHTTPClient(nil),
			nsgotest.Size(1080, 760),
			nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}),
		)
		if !app.Exists("id:adw-shell") || !app.Exists("id:adw-headerbar") || !app.Exists("id:adw-clamp") {
			t.Fatal("expected GNOME / libadwaita shell, HeaderBar, and AdwClamp")
		}
		if !app.Exists("id:cookie-input") || !app.Exists("id:claim-rewards-btn") || !app.Exists("id:verbose-switch") {
			t.Fatal("expected account, tasks, and settings controls on the single page")
		}
		app.Press("id:verbose-switch")
		var on bool
		app.Post(func() { on = st.verbose.GetUntracked() })
		app.Settle()
		if !on {
			t.Fatal("expected libadwaita Switch to turn on")
		}
	})
}
