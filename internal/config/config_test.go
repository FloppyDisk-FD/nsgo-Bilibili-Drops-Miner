package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestValidate(t *testing.T) {
	valid := MinerConfig{
		Cookie:                   "SESSDATA=abc; bili_jct=def",
		RoomIDs:                  []int{23612045},
		ThreadCount:              1,
		ReconnectDelaySeconds:    8,
		TaskQueryIntervalSeconds: 30,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*MinerConfig)
	}{
		{"empty cookie", func(c *MinerConfig) { c.Cookie = "  " }},
		{"empty rooms", func(c *MinerConfig) { c.RoomIDs = nil }},
		{"too many rooms", func(c *MinerConfig) {
			rooms := make([]int, MaxRoomCount+1)
			for i := range rooms {
				rooms[i] = i + 1
			}
			c.RoomIDs = rooms
		}},
		{"invalid room id", func(c *MinerConfig) { c.RoomIDs = []int{0} }},
		{"zero threads", func(c *MinerConfig) { c.ThreadCount = 0 }},
		{"too many threads", func(c *MinerConfig) { c.ThreadCount = MaxThreadCount + 1 }},
		{"zero reconnect", func(c *MinerConfig) { c.ReconnectDelaySeconds = 0 }},
		{"zero task interval", func(c *MinerConfig) { c.TaskQueryIntervalSeconds = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestParseRoomIDs(t *testing.T) {
	ids, err := ParseRoomIDs("23612045, 1017\n22608112, ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []int{23612045, 1017, 22608112}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("got %v want %v", ids, want)
	}
	if _, err := ParseRoomIDs("abc"); err == nil {
		t.Fatal("expected error for non-numeric room")
	}
	if _, err := ParseRoomIDs("0"); err == nil {
		t.Fatal("expected error for zero room")
	}
}

func TestParseTaskIDsAndNotifyURLs(t *testing.T) {
	got := ParseTaskIDs("https://api.bilibili.com/x/task/totalv2?csrf=xxx&task_ids=t1,t2&web_location=0.0")
	want := []string{"t1", "t2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseTaskIDs(url) = %v, want %v", got, want)
	}
	got = ParseTaskIDs("t1\nt2, t3&extra=1")
	want = []string{"t1", "t2", "t3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseTaskIDs(list) = %v, want %v", got, want)
	}

	urls := ParseNotifyURLs("gotifys://host/tok?priority=8&foo=bar, schan://KEY\nwecombot://bot")
	wantURLs := []string{
		"gotifys://host/tok?priority=8&foo=bar",
		"schan://KEY",
		"wecombot://bot",
	}
	if !reflect.DeepEqual(urls, wantURLs) {
		t.Fatalf("ParseNotifyURLs = %v, want %v", urls, wantURLs)
	}
}

func TestExtractRoomIDFromLiveURL(t *testing.T) {
	id, ok := ExtractRoomIDFromLiveURL("https://live.bilibili.com/blanc/23612045?liteVersion=true")
	if !ok || id != 23612045 {
		t.Fatalf("got (%d, %v), want (23612045, true)", id, ok)
	}
	id, ok = ExtractRoomIDFromLiveURL("https://live.bilibili.com/1017")
	if !ok || id != 1017 {
		t.Fatalf("got (%d, %v), want (1017, true)", id, ok)
	}
	if _, ok := ExtractRoomIDFromLiveURL("https://www.bilibili.com/"); ok {
		t.Fatal("expected false for non-live URL")
	}
}

func TestSaveAndLoadFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.json")
	in := FileConfig{
		Cookie:                   "SESSDATA=s; bili_jct=j; DedeUserID=1",
		RoomIDs:                  []int{23612045, 1017},
		ThreadCount:              4,
		ReconnectDelaySeconds:    10,
		TaskIDs:                  []string{"t1", "t2"},
		TaskQueryIntervalSeconds: 20,
		NotifyURLs:               []string{"gotify://host/tok"},
		NotifyOnTaskComplete:     true,
		AutoClaimRewards:         true,
		Verbose:                  true,
	}
	if err := SaveFile(path, in); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	out, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if !reflect.DeepEqual(out, in) {
		t.Fatalf("round trip mismatch:\ngot  %+v\nwant %+v", out, in)
	}
	if err := os.WriteFile(path, []byte("[]"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err == nil {
		t.Fatal("expected error for non-object JSON")
	}
}
