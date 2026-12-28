package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestAllTargets(t *testing.T) {
	var seen []string
	var gotifyKey string
	var gotifyPriority float64

	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		seen = append(seen, r.Method+" "+r.URL.Host+r.URL.Path)
		switch r.URL.Host + r.URL.Path {
		case "gotify.example.com/sub/message":
			gotifyKey = r.Header.Get("X-Gotify-Key")
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotifyPriority, _ = body["priority"].(float64)
			return jsonResponse(200, `{"id":1}`), nil
		case "sctapi.ftqq.com/SENDKEY123.send":
			return jsonResponse(200, `{"code":0}`), nil
		case "qyapi.weixin.qq.com/cgi-bin/webhook/send":
			if r.URL.Query().Get("key") != "BOTKEY" {
				return jsonResponse(400, `{"errcode":1}`), nil
			}
			return jsonResponse(200, `{"errcode":0}`), nil
		case "qyapi.weixin.qq.com/cgi-bin/gettoken":
			return jsonResponse(200, `{"access_token":"TOK"}`), nil
		case "qyapi.weixin.qq.com/cgi-bin/message/send":
			if r.URL.Query().Get("access_token") != "TOK" {
				return jsonResponse(401, `{"errcode":40014}`), nil
			}
			return jsonResponse(200, `{"errcode":0}`), nil
		default:
			return jsonResponse(404, `{}`), nil
		}
	})}

	n := New([]string{
		"gotifys://gotify.example.com/sub/MYTOKEN?priority=high",
		"schan://SENDKEY123",
		"https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=BOTKEY",
		"wxwork://CORPID/1000002/SUPERSECRET/?to=@all",
	}, client)
	if !n.Enabled() {
		t.Fatal("expected notifier to be enabled")
	}
	if !n.Notify(context.Background(), "Title", "Body") {
		t.Fatal("expected Notify to return true")
	}
	if gotifyKey != "MYTOKEN" || gotifyPriority != 8 {
		t.Fatalf("gotify header/priority = (%q, %v), want (MYTOKEN, 8)", gotifyKey, gotifyPriority)
	}
	if len(seen) != 5 {
		t.Fatalf("expected 5 HTTP calls, got %d: %v", len(seen), seen)
	}
}

func TestWxWorkRedactsSecretOnHTTPError(t *testing.T) {
	var logged []string
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(403, `{"errcode":60020}`), nil
	})}
	n := New([]string{"wxwork://CORP/123/MY_ULTRA_SECRET/"}, client)
	n.SetLogger(func(format string, args ...any) {
		logged = append(logged, format)
		for _, a := range args {
			if strings.Contains(strings.ToLower(stringFromAny(a)), "my_ultra_secret") {
				t.Fatalf("secret leaked in log arg: %v", a)
			}
		}
	})
	if n.Notify(context.Background(), "T", "B") {
		t.Fatal("expected false on 403")
	}
	if len(logged) == 0 {
		t.Fatal("expected warning log")
	}
}

func stringFromAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if e, ok := v.(error); ok {
		return e.Error()
	}
	return ""
}
