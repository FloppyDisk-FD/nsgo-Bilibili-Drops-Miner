// Package miner manages concurrent x25Kn watch-time heartbeat sessions, login watchdogs,
// task progress polling, and task completion notifications.
package miner

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/bili"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/config"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/notify"
)

// LogLevel identifies the severity of a miner log entry.
type LogLevel int

const (
	LogDebug LogLevel = iota
	LogInfo
	LogWarn
	LogError
)

func (l LogLevel) Label() string {
	switch l {
	case LogDebug:
		return "DEBUG"
	case LogInfo:
		return "INFO "
	case LogWarn:
		return "WARN "
	case LogError:
		return "ERROR"
	default:
		return "INFO "
	}
}

// LogEntry is one structured log message emitted by Miner.
type LogEntry struct {
	Time    time.Time
	Level   LogLevel
	Scope   string
	Message string
}

// Format renders entry as a compact or verbose line.
func (e LogEntry) Format(verbose bool) string {
	ts := e.Time.Format("15:04:05")
	if verbose {
		if e.Scope != "" {
			return fmt.Sprintf("%s | %s | %-18s | %s", ts, e.Level.Label(), e.Scope, e.Message)
		}
		return fmt.Sprintf("%s | %s | %s", ts, e.Level.Label(), e.Message)
	}
	return fmt.Sprintf("%s | %s", ts, e.Message)
}

// Options customizes Miner timing and HTTP dependencies (useful for testing).
type Options struct {
	HTTPClient             *http.Client
	StaggerDelay           time.Duration // default 1s; set negative to disable stagger
	LoginWatchdogInterval  time.Duration // default 60s
	OnLog                  func(LogEntry)
	OnTaskProgress         func(progresses []bili.TaskProgress, taskIDs []string)
	OnLoginInvalidated     func(reason string)
}

type sessionPlan struct {
	roomID    int
	sessionNo int
	index     int
}

// Miner coordinates multi-room, multi-session x25Kn heartbeat workers.
type Miner struct {
	mu                     sync.RWMutex
	cfg                    config.MinerConfig
	httpClient             *http.Client
	staggerDelay           time.Duration
	loginWatchdogInterval  time.Duration
	onLog                  func(LogEntry)
	onTaskProgress         func([]bili.TaskProgress, []string)
	onLoginInvalidated     func(string)

	notifier *notify.Notifier
	clients  map[*bili.Client]struct{}

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	started          atomic.Bool
	uid              atomic.Int64
	uname            atomic.Value // string
	activeSessions   atomic.Int64
	loginInvalidated atomic.Bool
	verbose          atomic.Bool

	doneCh chan struct{}
}

// New creates a new Miner for cfg. Call Run() in a goroutine or Start().
func New(cfg config.MinerConfig, opts Options) *Miner {
	stagger := opts.StaggerDelay
	if stagger == 0 {
		stagger = time.Second
	} else if stagger < 0 {
		stagger = 0
	}
	watchdog := opts.LoginWatchdogInterval
	if watchdog <= 0 {
		watchdog = 60 * time.Second
	}
	notifier := notify.New(cfg.NotifyURLs, opts.HTTPClient)
	m := &Miner{
		cfg:                   cloneConfig(cfg),
		httpClient:            opts.HTTPClient,
		staggerDelay:          stagger,
		loginWatchdogInterval: watchdog,
		onLog:                 opts.OnLog,
		onTaskProgress:        opts.OnTaskProgress,
		onLoginInvalidated:    opts.OnLoginInvalidated,
		notifier:              notifier,
		clients:               make(map[*bili.Client]struct{}),
		doneCh:                make(chan struct{}),
	}
	m.uname.Store("")
	notifier.SetLogger(func(format string, args ...any) {
		m.log(LogWarn, "notify", format, args...)
	})
	return m
}

func cloneConfig(c config.MinerConfig) config.MinerConfig {
	c.RoomIDs = append([]int(nil), c.RoomIDs...)
	c.TaskIDs = append([]string(nil), c.TaskIDs...)
	c.NotifyURLs = append([]string(nil), c.NotifyURLs...)
	return c
}

// SetVerbose toggles debug-level log emission.
func (m *Miner) SetVerbose(on bool) { m.verbose.Store(on) }

// UID returns the verified account UID after Run() probes login.
func (m *Miner) UID() int64 { return m.uid.Load() }

// UName returns the verified account name.
func (m *Miner) UName() string {
	s, _ := m.uname.Load().(string)
	return s
}

// LoginInvalidated reports whether the miner stopped due to an expired or switched Cookie.
func (m *Miner) LoginInvalidated() bool { return m.loginInvalidated.Load() }

// ActiveSessions returns the count of running room session workers.
func (m *Miner) ActiveSessions() int { return int(m.activeSessions.Load()) }

// Done is closed when Run() finishes and all session goroutines have exited.
func (m *Miner) Done() <-chan struct{} { return m.doneCh }

// Config returns a snapshot copy of the current MinerConfig.
func (m *Miner) Config() config.MinerConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return cloneConfig(m.cfg)
}

// UpdateCookie hot-updates the cookie across all active clients.
func (m *Miner) UpdateCookie(newCookie string) {
	m.mu.Lock()
	m.cfg.Cookie = newCookie
	clients := make([]*bili.Client, 0, len(m.clients))
	for cl := range m.clients {
		clients = append(clients, cl)
	}
	m.mu.Unlock()
	for _, cl := range clients {
		cl.UpdateCookie(newCookie)
	}
}

// UpdateTaskIDs hot-updates the tracked task IDs.
func (m *Miner) UpdateTaskIDs(taskIDs []string) {
	m.mu.Lock()
	m.cfg.TaskIDs = append([]string(nil), taskIDs...)
	m.mu.Unlock()
}

// UpdateNotifyURLs hot-updates notification URLs.
func (m *Miner) UpdateNotifyURLs(urls []string) {
	m.mu.Lock()
	m.cfg.NotifyURLs = append([]string(nil), urls...)
	m.mu.Unlock()
	m.notifier.UpdateURLs(urls)
}

// UpdateRuntimeParams hot-updates timing and notification flags.
func (m *Miner) UpdateRuntimeParams(reconnectDelaySec, taskIntervalSec int, notifyOnComplete bool) {
	m.mu.Lock()
	if reconnectDelaySec > 0 {
		m.cfg.ReconnectDelaySeconds = reconnectDelaySec
	}
	if taskIntervalSec > 0 {
		m.cfg.TaskQueryIntervalSeconds = taskIntervalSec
	}
	m.cfg.NotifyOnTaskComplete = notifyOnComplete
	m.mu.Unlock()
}

// Stop cancels all running sessions. Safe to call multiple times or before Run.
func (m *Miner) Stop() {
	m.mu.RLock()
	cancel := m.cancel
	m.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

func (m *Miner) log(level LogLevel, scope, format string, args ...any) {
	if level == LogDebug && !m.verbose.Load() {
		return
	}
	if m.onLog == nil {
		return
	}
	m.onLog(LogEntry{
		Time:    time.Now(),
		Level:   level,
		Scope:   scope,
		Message: fmt.Sprintf(format, args...),
	})
}

func (m *Miner) probeLogin(ctx context.Context) (bili.SelfInfo, error) {
	m.mu.RLock()
	cookie := m.cfg.Cookie
	m.mu.RUnlock()
	cl := bili.NewClient(cookie, m.httpClient)
	return cl.GetSelfInfo(ctx)
}

func (m *Miner) buildPlans() []sessionPlan {
	m.mu.RLock()
	rooms := append([]int(nil), m.cfg.RoomIDs...)
	threads := m.cfg.ThreadCount
	m.mu.RUnlock()
	plans := make([]sessionPlan, 0, len(rooms)*threads)
	idx := 1
	for _, r := range rooms {
		for s := 1; s <= threads; s++ {
			plans = append(plans, sessionPlan{roomID: r, sessionNo: s, index: idx})
			idx++
		}
	}
	return plans
}

// Run validates the config, probes login, spawns staggered session workers,
// runs the 60s login watchdog, and blocks until stopped and all workers exit.
func (m *Miner) Run(parentCtx context.Context) error {
	if !m.started.CompareAndSwap(false, true) {
		return errors.New("miner 已经在运行中")
	}
	defer close(m.doneCh)

	if err := m.Config().Validate(); err != nil {
		return err
	}
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(parentCtx)
	m.mu.Lock()
	m.ctx = ctx
	m.cancel = cancel
	m.mu.Unlock()
	defer cancel()

	self, err := m.probeLogin(ctx)
	if err != nil {
		return fmt.Errorf("校验登录状态失败: %s", bili.SanitizeError(err))
	}
	if !self.LoggedIn {
		m.loginInvalidated.Store(true)
		if m.onLoginInvalidated != nil {
			m.onLoginInvalidated("Cookie 已失效，无法启动")
		}
		return errors.New("Cookie 已失效，无法启动")
	}
	m.uid.Store(self.UID)
	m.uname.Store(self.UName)
	m.log(LogInfo, "miner", "登录成功: %s (UID: %d)", self.UName, self.UID)

	plans := m.buildPlans()
	cfgSnap := m.Config()
	m.log(LogInfo, "miner", "开始运行: 房间 %v，每房间 %d 个连接", cfgSnap.RoomIDs, cfgSnap.ThreadCount)
	if len(cfgSnap.TaskIDs) > 0 {
		m.log(LogInfo, "miner", "任务追踪已开启，每 %d 秒查询一次", cfgSnap.TaskQueryIntervalSeconds)
	} else {
		m.log(LogInfo, "miner", "任务追踪未开启（未设置任务 ID）")
	}
	if m.notifier.Enabled() {
		m.log(LogInfo, "miner", "通知推送已开启（%d 个地址）", len(cfgSnap.NotifyURLs))
	} else if len(cfgSnap.NotifyURLs) > 0 {
		m.log(LogWarn, "miner", "通知地址已配置但推送服务不可用")
	}

	for _, plan := range plans {
		m.wg.Add(1)
		go m.runSession(ctx, plan)
	}

	ticker := time.NewTicker(m.loginWatchdogInterval)
	defer ticker.Stop()

loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-ticker.C:
			checkCtx, checkCancel := context.WithTimeout(ctx, 15*time.Second)
			checked, err := m.probeLogin(checkCtx)
			checkCancel()
			if err != nil {
				if ctx.Err() != nil {
					break loop
				}
				m.log(LogWarn, "watchdog", "登录状态复检失败，将稍后重试: %s", bili.SanitizeError(err))
				continue
			}
			if !checked.LoggedIn {
				m.log(LogError, "watchdog", "Cookie 已失效，正在自动停止")
				m.loginInvalidated.Store(true)
				if m.onLoginInvalidated != nil {
					m.onLoginInvalidated("Cookie 已失效")
				}
				cancel()
				break loop
			}
			if checked.UID != m.uid.Load() {
				m.log(LogError, "watchdog", "Cookie 所属账号已变化，正在自动停止")
				m.loginInvalidated.Store(true)
				if m.onLoginInvalidated != nil {
					m.onLoginInvalidated("Cookie 所属账号已变化")
				}
				cancel()
				break loop
			}
		}
	}

	m.wg.Wait()
	m.log(LogInfo, "miner", "所有连接已停止")
	return nil
}

func (m *Miner) runSession(ctx context.Context, plan sessionPlan) {
	defer m.wg.Done()
	scope := fmt.Sprintf("room-%d-s%d", plan.roomID, plan.sessionNo)

	if plan.index > 1 && m.staggerDelay > 0 {
		wait := time.Duration(plan.index-1) * m.staggerDelay
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
	if ctx.Err() != nil {
		return
	}

	m.mu.RLock()
	cookie := m.cfg.Cookie
	m.mu.RUnlock()

	client := bili.NewClient(cookie, m.httpClient)
	client.SetLoggers(
		func(f string, a ...any) { m.log(LogDebug, scope, f, a...) },
		func(f string, a ...any) { m.log(LogInfo, scope, f, a...) },
		func(f string, a ...any) { m.log(LogWarn, scope, f, a...) },
	)

	m.mu.Lock()
	client.UpdateCookie(m.cfg.Cookie)
	m.clients[client] = struct{}{}
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.clients, client)
		m.mu.Unlock()
	}()

	m.activeSessions.Add(1)
	defer m.activeSessions.Add(-1)

	primary := plan.sessionNo == 1
	m.log(LogInfo, scope, "直播间 %d 连接 #%d 已启动", plan.roomID, plan.sessionNo)

	var innerWG sync.WaitGroup
	innerWG.Add(1)
	go func() {
		defer innerWG.Done()
		m.traceHeartbeatLoop(ctx, client, plan.roomID, scope, primary)
	}()
	if primary {
		innerWG.Add(1)
		go func() {
			defer innerWG.Done()
			m.taskMonitorLoop(ctx, client, plan.roomID, scope)
		}()
	}
	innerWG.Wait()
}

func (m *Miner) reconnectDelay() time.Duration {
	m.mu.RLock()
	sec := m.cfg.ReconnectDelaySeconds
	m.mu.RUnlock()
	if sec < 5 {
		return 5 * time.Second
	}
	return time.Duration(sec) * time.Second
}

func (m *Miner) traceHeartbeatLoop(ctx context.Context, client *bili.Client, roomID int, scope string, primary bool) {
	var session *bili.LiveTraceSession
	logEvent := func(level LogLevel, format string, args ...any) {
		if !primary && level != LogDebug {
			level = LogDebug
		}
		m.log(level, scope, format, args...)
	}

	for ctx.Err() == nil {
		wait := 60 * time.Second
		if session == nil {
			if err := client.RoomEntryAction(ctx, roomID); err != nil {
				if ctx.Err() != nil {
					return
				}
				logEvent(LogWarn, "直播间 %d 观看时长上报失败: %s", roomID, bili.SanitizeError(err))
				wait = m.reconnectDelay()
			} else if sess, err := client.LiveTraceEnter(ctx, roomID); err != nil {
				if ctx.Err() != nil {
					return
				}
				logEvent(LogWarn, "直播间 %d 观看时长上报失败: %s", roomID, bili.SanitizeError(err))
				wait = m.reconnectDelay()
			} else {
				session = &sess
				wait = maxDuration(5*time.Second, time.Duration(sess.HeartbeatInterval)*time.Second)
				logEvent(LogInfo, "直播间 %d 观看时长上报已启动", roomID)
			}
		} else {
			next, err := client.LiveTraceHeartbeat(ctx, *session)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				logEvent(LogWarn, "直播间 %d 观看时长上报失败: %s", roomID, bili.SanitizeError(err))
				session = nil
				wait = m.reconnectDelay()
			} else {
				session = &next
				wait = maxDuration(5*time.Second, time.Duration(next.HeartbeatInterval)*time.Second)
				m.log(LogDebug, scope, "x25Kn heartbeat success seq=%d ets=%d interval=%v", next.SeqID, next.ETS, wait)
			}
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

type taskSnap struct {
	cur    float64
	limit  float64
	status int
}

func (m *Miner) taskMonitorLoop(ctx context.Context, client *bili.Client, roomID int, scope string) {
	lastSnapshot := make(map[string]taskSnap)
	notifiedCompleted := make(map[string]struct{})

	for ctx.Err() == nil {
		m.mu.RLock()
		taskIDs := append([]string(nil), m.cfg.TaskIDs...)
		interval := m.cfg.TaskQueryIntervalSeconds
		notifyEnabled := m.cfg.NotifyOnTaskComplete
		reconnect := m.cfg.ReconnectDelaySeconds
		m.mu.RUnlock()

		wait := maxDuration(10*time.Second, time.Duration(interval)*time.Second)
		if len(taskIDs) > 0 {
			progresses, err := client.GetTaskProgress(ctx, taskIDs)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				m.log(LogDebug, scope, "查询任务进度失败: %s", bili.SanitizeError(err))
				wait = maxDuration(10*time.Second, time.Duration(reconnect)*time.Second)
			} else {
				if m.onTaskProgress != nil {
					m.onTaskProgress(progresses, taskIDs)
				}
				if len(progresses) == 0 {
					m.log(LogWarn, scope, "未获取到任务进度，请检查任务 ID 是否正确")
				} else {
					for _, task := range progresses {
						key := task.TaskID
						cur := taskSnap{cur: task.CurValue, limit: task.LimitValue, status: task.Status}
						if prev, exists := lastSnapshot[key]; !exists || prev != cur {
							m.log(LogInfo, scope, "任务进度: %s %s/%s", task.TaskName, formatTaskNum(task.CurValue), formatTaskNum(task.LimitValue))
							lastSnapshot[key] = cur
						}
						if notifyEnabled && task.IsCompleted() {
							if _, sent := notifiedCompleted[key]; !sent {
								notifiedCompleted[key] = struct{}{}
								m.log(LogInfo, scope, "任务完成: %s (%s/%s)", task.TaskName, formatTaskNum(task.CurValue), formatTaskNum(task.LimitValue))
								t := task
								go m.sendTaskNotification(ctx, roomID, scope, t)
							}
						}
					}
				}
			}
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (m *Miner) sendTaskNotification(ctx context.Context, roomID int, scope string, task bili.TaskProgress) {
	if !m.notifier.Enabled() {
		return
	}
	nCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	title := "Bilibili 任务完成"
	body := fmt.Sprintf("直播间: %d\n任务: %s\n进度: %s/%s", roomID, task.TaskName, formatTaskNum(task.CurValue), formatTaskNum(task.LimitValue))
	if m.notifier.Notify(nCtx, title, body) {
		m.log(LogInfo, scope, "已发送通知: %s", task.TaskName)
	}
}

func maxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
