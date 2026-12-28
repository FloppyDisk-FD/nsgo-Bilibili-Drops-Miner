// Package config holds miner configuration, validation, parsers, and atomic JSON I/O.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const (
	// MaxThreadCount caps concurrent sessions per room, matching the original WebUI/GUI limit.
	MaxThreadCount = 128
	// MaxRoomCount caps the number of rooms watched concurrently.
	MaxRoomCount = 16

	DefaultThreadCount         = 1
	DefaultReconnectDelaySec   = 8
	DefaultTaskQueryInterval   = 30
	DefaultNotifyOnTaskDone    = true
)

// MinerConfig holds runtime settings for BilibiliWatchTimeMiner.
type MinerConfig struct {
	Cookie                   string
	RoomIDs                  []int
	ThreadCount              int
	ReconnectDelaySeconds    int
	TaskIDs                  []string
	TaskQueryIntervalSeconds int
	NotifyURLs               []string
	NotifyOnTaskComplete     bool
}

// Validate checks configuration bounds and required fields.
func (c MinerConfig) Validate() error {
	if trimSpace(c.Cookie) == "" {
		return errors.New("Cookie 不能为空")
	}
	if len(c.RoomIDs) == 0 {
		return errors.New("房间号不能为空")
	}
	if len(c.RoomIDs) > MaxRoomCount {
		return fmt.Errorf("房间数不能超过 %d", MaxRoomCount)
	}
	for _, id := range c.RoomIDs {
		if id <= 0 {
			return fmt.Errorf("存在非法房间号: %d", id)
		}
	}
	if c.ThreadCount <= 0 {
		return errors.New("每房间线程数必须大于 0")
	}
	if c.ThreadCount > MaxThreadCount {
		return fmt.Errorf("每房间线程数不能超过 %d", MaxThreadCount)
	}
	if c.ReconnectDelaySeconds <= 0 {
		return errors.New("重连延迟必须大于 0")
	}
	if c.TaskQueryIntervalSeconds <= 0 {
		return errors.New("任务查询间隔必须大于 0")
	}
	return nil
}

// FileConfig matches config.example.json from BiliBiliDropsMiner.
type FileConfig struct {
	Cookie                   string   `json:"cookie"`
	RoomIDs                  []int    `json:"room_ids"`
	ThreadCount              int      `json:"thread_count"`
	ReconnectDelaySeconds    int      `json:"reconnect_delay_seconds"`
	TaskIDs                  []string `json:"task_ids"`
	TaskQueryIntervalSeconds int      `json:"task_query_interval_seconds"`
	NotifyURLs               []string `json:"notify_urls"`
	NotifyOnTaskComplete     bool     `json:"notify_on_task_complete"`
	AutoClaimRewards         bool     `json:"auto_claim_rewards"`
	Verbose                  bool     `json:"verbose"`
}

// DefaultFileConfig returns sensible defaults for a new config file.
func DefaultFileConfig() FileConfig {
	return FileConfig{
		RoomIDs:                  []int{23612045},
		ThreadCount:              DefaultThreadCount,
		ReconnectDelaySeconds:    DefaultReconnectDelaySec,
		TaskIDs:                  []string{},
		TaskQueryIntervalSeconds: DefaultTaskQueryInterval,
		NotifyURLs:               []string{},
		NotifyOnTaskComplete:     DefaultNotifyOnTaskDone,
	}
}

// LoadFile reads and parses a JSON configuration file.
func LoadFile(path string) (FileConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return FileConfig{}, err
	}
	return DecodeFileConfig(data)
}

// DecodeFileConfig parses JSON config bytes, preserving defaults for omitted fields.
func DecodeFileConfig(data []byte) (FileConfig, error) {
	// Ensure input is a JSON object.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return FileConfig{}, err
	}
	if raw == nil {
		return FileConfig{}, errors.New("配置文件必须是 JSON 对象")
	}
	cfg := DefaultFileConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return FileConfig{}, err
	}
	if cfg.ThreadCount == 0 {
		cfg.ThreadCount = DefaultThreadCount
	}
	if cfg.ReconnectDelaySeconds == 0 {
		cfg.ReconnectDelaySeconds = DefaultReconnectDelaySec
	}
	if cfg.TaskQueryIntervalSeconds == 0 {
		cfg.TaskQueryIntervalSeconds = DefaultTaskQueryInterval
	}
	if cfg.RoomIDs == nil {
		cfg.RoomIDs = []int{}
	}
	if cfg.TaskIDs == nil {
		cfg.TaskIDs = []string{}
	}
	if cfg.NotifyURLs == nil {
		cfg.NotifyURLs = []string{}
	}
	return cfg, nil
}

// SaveFile writes cfg atomically using a temporary file in the same directory.
// On POSIX systems new files are created with mode 0600, preserving existing mode if present.
func SaveFile(path string, cfg FileConfig) error {
	if cfg.RoomIDs == nil {
		cfg.RoomIDs = []int{}
	}
	if cfg.TaskIDs == nil {
		cfg.TaskIDs = []string{}
	}
	if cfg.NotifyURLs == nil {
		cfg.NotifyURLs = []string{}
	}
	payload, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	payload = append(payload, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	base := filepath.Base(path)
	tmp, err := os.CreateTemp(dir, fmt.Sprintf("%s.tmp%d-*", base, os.Getpid()))
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if runtime.GOOS != "windows" {
		_ = tmp.Chmod(0o600)
	}
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(path); err == nil {
			_ = os.Chmod(tmpPath, fi.Mode().Perm())
		}
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (c FileConfig) ToMinerConfig() MinerConfig {
	return MinerConfig{
		Cookie:                   trimSpace(c.Cookie),
		RoomIDs:                  append([]int(nil), c.RoomIDs...),
		ThreadCount:              c.ThreadCount,
		ReconnectDelaySeconds:    c.ReconnectDelaySeconds,
		TaskIDs:                  append([]string(nil), c.TaskIDs...),
		TaskQueryIntervalSeconds: c.TaskQueryIntervalSeconds,
		NotifyURLs:               append([]string(nil), c.NotifyURLs...),
		NotifyOnTaskComplete:     c.NotifyOnTaskComplete,
	}
}
