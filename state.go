package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/bili"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/config"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/miner"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/ui"
)

const (
	maxLogLines      = 5000
	secretCookieKey  = "bilibili.cookie"
	storageTabKey    = "ui.tab"
	storageRoomsKey  = "cfg.rooms"
	storageTaskIDs   = "cfg.task_ids"
	storageNotifyURL = "cfg.notify_urls"
	storageThreads   = "cfg.threads"
	storageReconnect = "cfg.reconnect_delay"
	storageInterval  = "cfg.task_interval"
	storageVerbose   = "cfg.verbose"
	storageMuteTask  = "cfg.disable_task_notify"
	storageAutoClaim = "cfg.auto_claim"
)

type accountKind int

const (
	accountEmpty accountKind = iota
	accountChecking
	accountValid
	accountInvalid
	accountError
)

type accountStatus struct {
	kind   accountKind
	cookie string
	uid    int64
	uname  string
}

type webMode int

const (
	webModeNone webMode = iota
	webModeCookie
	webModeRoom
	webModeTask
)

// AppOptions allows injecting fake HTTP transport and faster timings for tests.
type AppOptions struct {
	HTTPClient            *http.Client
	AccountDebounce       time.Duration
	AccountRecheck        time.Duration
	LiveWatchInterval     time.Duration
	QRPollInterval        time.Duration
	QRMaxDuration         time.Duration
	StaggerDelay          time.Duration
	LoginWatchdogInterval time.Duration
	DisableSecrets        bool
}

// AppState owns all reactive signals, background controllers, and dialogs.
type AppState struct {
	app     *core.Scope
	opts    AppOptions
	toaster *ui.Toaster

	// Config form signals.
	cookie            *core.Signal[string]
	cookieVisible     *core.Signal[bool]
	roomsText         *core.Signal[string]
	taskIDsText       *core.Signal[string]
	notifyURLsText    *core.Signal[string]
	threads           *core.Signal[float64]
	reconnectDelay    *core.Signal[float64]
	taskInterval      *core.Signal[float64]
	verbose           *core.Signal[bool]
	disableTaskNotify *core.Signal[bool]
	autoClaimRewards  *core.Signal[bool]

	// Runtime state signals.
	activeTab      *core.Signal[int]
	running        *core.Signal[bool]
	stopping       *core.Signal[bool]
	account        *core.Signal[accountStatus]
	liveWatchText  *core.Signal[string]
	taskText       *core.Signal[string]
	tasks          *core.Signal[[]bili.TaskProgress]
	tasksRefreshing *core.Signal[bool]
	claiming       *core.Signal[bool]
	mode1Loading   *core.Signal[bool]
	logsExpanded   *core.Signal[bool]
	logs           *core.Signal[[]string]
	logVersion     *core.Signal[int]

	// Dialog state signals.
	aboutOpen      *core.Signal[bool]
	qrOpen         *core.Signal[bool]
	qrImage        *core.Signal[*image.RGBA]
	qrImageVersion *core.Signal[uint64]
	qrStatusText   *core.Signal[string]
	qrCanRetry     *core.Signal[bool]

	webOpen      *core.Signal[bool]
	webMode      *core.Signal[webMode]
	webURL       *core.Signal[string]
	webStartURL  *core.Signal[string]
	webStatus    *core.Signal[string]
	webBusy      *core.Signal[bool]
	webCanBack   *core.Signal[bool]
	webCanFwd    *core.Signal[bool]
	webRef       *core.Ref
	webPollGen   int

	groupOpen    *core.Signal[bool]
	groupRoomID  *core.Signal[int]
	groupOptions *core.Signal[[]bili.TaskGroup]
	groupChoice  *core.Signal[int]

	// Internal controller state (engine goroutine unless mutex-protected).
	activeMiner      *miner.Miner
	runningUID       int64
	autoStopPending  bool
	accountGen       int
	accountDebounce  func() bool
	accountRecheck   func() bool
	taskPollStop     func() bool
	watchPollStop    func() bool
	watchGen         int
	watchInFlight    bool
	watchBaselines   map[int]int64
	watchRUIDs       map[int]int64
	taskRefreshBusy  bool
	taskRefreshQueue bool

	autoClaimMu      sync.Mutex
	autoClaimCtxKey  string
	autoClaimHandled map[string]struct{}
	autoClaimPending map[string]struct{}

	qrGen    int
	qrCancel context.CancelFunc
	shutDown bool

	// Persistence guards.
	storageLoaded bool
}

// NewAppState creates the reactive app state bound to cx.
func NewAppState(cx *core.Scope, opts AppOptions) *AppState {
	if opts.AccountDebounce <= 0 {
		opts.AccountDebounce = 400 * time.Millisecond
	}
	if opts.AccountRecheck <= 0 {
		opts.AccountRecheck = 60 * time.Second
	}
	if opts.LiveWatchInterval <= 0 {
		opts.LiveWatchInterval = 3 * time.Second
	}
	if opts.QRPollInterval <= 0 {
		opts.QRPollInterval = 2 * time.Second
	}
	if opts.QRMaxDuration <= 0 {
		opts.QRMaxDuration = 180 * time.Second
	}

	s := &AppState{
		app:               cx,
		opts:              opts,
		toaster:           ui.NewToaster(cx),
		cookie:            core.NewSignal(cx, ""),
		cookieVisible:     core.NewSignal(cx, false),
		roomsText:         core.NewSignal(cx, "23612045"),
		taskIDsText:       core.NewSignal(cx, ""),
		notifyURLsText:    core.NewSignal(cx, ""),
		threads:           core.NewSignal(cx, float64(config.DefaultThreadCount)),
		reconnectDelay:    core.NewSignal(cx, float64(config.DefaultReconnectDelaySec)),
		taskInterval:      core.NewSignal(cx, float64(config.DefaultTaskQueryInterval)),
		verbose:           core.NewSignal(cx, false),
		disableTaskNotify: core.NewSignal(cx, false),
		autoClaimRewards:  core.NewSignal(cx, false),

		activeTab:       core.NewSignal(cx, 0),
		running:         core.NewSignal(cx, false),
		stopping:        core.NewSignal(cx, false),
		account:         core.NewSignal(cx, accountStatus{kind: accountEmpty}),
		liveWatchText:   core.NewSignal(cx, ""),
		taskText:        core.NewSignal(cx, ""),
		tasks:           core.NewSignalFunc(cx, []bili.TaskProgress(nil), func(a, b []bili.TaskProgress) bool { return false }),
		tasksRefreshing: core.NewSignal(cx, false),
		claiming:        core.NewSignal(cx, false),
		mode1Loading:    core.NewSignal(cx, false),
		logsExpanded:    core.NewSignal(cx, false),
		logs:            core.NewSignalFunc(cx, []string(nil), func(a, b []string) bool { return false }),
		logVersion:      core.NewSignal(cx, 0),

		aboutOpen:      core.NewSignal(cx, false),
		qrOpen:         core.NewSignal(cx, false),
		qrImage:        core.NewSignal[*image.RGBA](cx, nil),
		qrImageVersion: core.NewSignal(cx, uint64(0)),
		qrStatusText:   core.NewSignal(cx, ""),
		qrCanRetry:     core.NewSignal(cx, false),

		webOpen:     core.NewSignal(cx, false),
		webMode:     core.NewSignal(cx, webModeNone),
		webURL:      core.NewSignal(cx, ""),
		webStartURL: core.NewSignal(cx, ""),
		webStatus:   core.NewSignal(cx, ""),
		webBusy:     core.NewSignal(cx, false),
		webCanBack:  core.NewSignal(cx, false),
		webCanFwd:   core.NewSignal(cx, false),
		webRef:      &core.Ref{},

		groupOpen:    core.NewSignal(cx, false),
		groupRoomID:  core.NewSignal(cx, 0),
		groupOptions: core.NewSignalFunc(cx, []bili.TaskGroup(nil), func(a, b []bili.TaskGroup) bool { return false }),
		groupChoice:  core.NewSignal(cx, 0),

		watchBaselines:   make(map[int]int64),
		watchRUIDs:       make(map[int]int64),
		autoClaimHandled: make(map[string]struct{}),
		autoClaimPending: make(map[string]struct{}),
	}

	s.loadPersisted()

	// React to cookie edits with debounced account verification and secure persistence.
	cx.Effect(func() {
		ck := s.cookie.Get()
		s.onCookieChanged(ck)
	})

	// Persist non-secret settings whenever they change.
	cx.Effect(func() {
		if !s.storageLoaded {
			return
		}
		st := cx.Storage()
		_ = st.SetItem(storageTabKey, fmt.Sprintf("%d", s.activeTab.Get()))
		_ = st.SetItem(storageRoomsKey, s.roomsText.Get())
		_ = st.SetItem(storageTaskIDs, s.taskIDsText.Get())
		_ = st.SetItem(storageNotifyURL, s.notifyURLsText.Get())
		_ = st.SetItem(storageThreads, fmt.Sprintf("%d", int(s.threads.Get())))
		_ = st.SetItem(storageReconnect, fmt.Sprintf("%d", int(s.reconnectDelay.Get())))
		_ = st.SetItem(storageInterval, fmt.Sprintf("%d", int(s.taskInterval.Get())))
		_ = st.SetItem(storageVerbose, boolStr(s.verbose.Get()))
		_ = st.SetItem(storageMuteTask, boolStr(s.disableTaskNotify.Get()))
		_ = st.SetItem(storageAutoClaim, boolStr(s.autoClaimRewards.Get()))
	})

	// Hot-sync mutable parameters to the running miner.
	cx.Effect(func() {
		v := s.verbose.Get()
		rd := int(s.reconnectDelay.Get())
		ti := int(s.taskInterval.Get())
		notifyOn := !s.disableTaskNotify.Get()
		tasksRaw := s.taskIDsText.Get()
		notifyRaw := s.notifyURLsText.Get()
		if m := s.activeMiner; m != nil {
			m.SetVerbose(v)
			m.UpdateRuntimeParams(rd, ti, notifyOn)
			m.UpdateTaskIDs(config.ParseTaskIDs(tasksRaw))
			m.UpdateNotifyURLs(config.ParseNotifyURLs(notifyRaw))
		}
	})

	cx.Cleanup(func() {
		s.Shutdown()
	})

	return s
}

func boolStr(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func parseBool(s string) bool {
	return s == "1" || strings.EqualFold(s, "true")
}

func (s *AppState) loadPersisted() {
	st := s.app.Storage()
	if v, ok := st.GetItem(storageTabKey); ok {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n >= 0 && n <= 2 {
			s.activeTab.Set(n)
		}
	}
	if v, ok := st.GetItem(storageRoomsKey); ok && strings.TrimSpace(v) != "" {
		s.roomsText.Set(v)
	}
	if v, ok := st.GetItem(storageTaskIDs); ok {
		s.taskIDsText.Set(v)
	}
	if v, ok := st.GetItem(storageNotifyURL); ok {
		s.notifyURLsText.Set(v)
	}
	if v, ok := st.GetItem(storageThreads); ok {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n >= 1 && n <= config.MaxThreadCount {
			s.threads.Set(float64(n))
		}
	}
	if v, ok := st.GetItem(storageReconnect); ok {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n >= 1 {
			s.reconnectDelay.Set(float64(n))
		}
	}
	if v, ok := st.GetItem(storageInterval); ok {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n >= 10 {
			s.taskInterval.Set(float64(n))
		}
	}
	if v, ok := st.GetItem(storageVerbose); ok {
		s.verbose.Set(parseBool(v))
	}
	if v, ok := st.GetItem(storageMuteTask); ok {
		s.disableTaskNotify.Set(parseBool(v))
	}
	if v, ok := st.GetItem(storageAutoClaim); ok {
		s.autoClaimRewards.Set(parseBool(v))
	}
	s.storageLoaded = true

	// Load Cookie from platform secure store asynchronously.
	if !s.opts.DisableSecrets {
		sec := s.app.Secrets()
		go func() {
			val, found, err := sec.Get(secretCookieKey)
			if err != nil || !found || strings.TrimSpace(val) == "" {
				return
			}
			s.app.Post(func() {
				if strings.TrimSpace(s.cookie.GetUntracked()) == "" {
					s.cookie.Set(val)
				}
			})
		}()
	}
}

func (s *AppState) saveCookieSecret(cookie string) {
	if s.opts.DisableSecrets {
		return
	}
	trimmed := strings.TrimSpace(cookie)
	sec := s.app.Secrets()
	go func() {
		if trimmed == "" {
			_ = sec.Delete(secretCookieKey)
			return
		}
		err := sec.Set(secretCookieKey, trimmed)
		if errors.Is(err, core.ErrSecretsUnavailable) {
			return
		}
	}()
}

// ---------- Logging ----------

func (s *AppState) appendLog(entry miner.LogEntry) {
	line := entry.Format(s.verbose.GetUntracked())
	lines := s.logs.GetUntracked()
	next := make([]string, len(lines), len(lines)+1)
	copy(next, lines)
	next = append(next, line)
	if len(next) > maxLogLines {
		next = next[len(next)-maxLogLines:]
	}
	s.logs.Set(next)
	s.logVersion.Set(s.logVersion.GetUntracked() + 1)
}

func (s *AppState) logInfo(scope, format string, args ...any) {
	s.appendLog(miner.LogEntry{Time: time.Now(), Level: miner.LogInfo, Scope: scope, Message: fmt.Sprintf(format, args...)})
}

func (s *AppState) logWarn(scope, format string, args ...any) {
	s.appendLog(miner.LogEntry{Time: time.Now(), Level: miner.LogWarn, Scope: scope, Message: fmt.Sprintf(format, args...)})
}

// ClearLogs empties the in-app log buffer.
func (s *AppState) ClearLogs() {
	s.logs.Set(nil)
	s.logVersion.Set(s.logVersion.GetUntracked() + 1)
}

// ---------- Alerts & Toasts ----------

func (s *AppState) showAlert(title, msg string) {
	s.app.ShowAlert(core.AlertConfig{
		Title:   title,
		Message: msg,
	}, nil)
}

func (s *AppState) toast(kind ui.ToastType, title, desc string) {
	s.toaster.Show(ui.ToastContent{
		Type:        kind,
		Title:       title,
		Description: desc,
	})
}

// SelectTab switches the active top-level section with native selection haptic feedback.
func (s *AppState) SelectTab(idx int) {
	if idx < 0 || idx > 2 {
		return
	}
	if s.activeTab.GetUntracked() == idx {
		return
	}
	s.activeTab.Set(idx)
	mobile.PlayHaptic(s.app, mobile.HapticSelection)
}

func (s *AppState) notifyTaskCompleted(id, title, body string) {
	if s.disableTaskNotify.GetUntracked() {
		return
	}
	s.app.NotificationPermission(func(p core.NotificationPermission) {
		if p != core.NotificationsGranted {
			return
		}
		_ = s.app.ShowNotification(core.Notification{
			ID:    "task-" + id,
			Title: title,
			Body:  body,
		}, nil)
	})
}

// ---------- Account Status Controller ----------

func (s *AppState) onCookieChanged(raw string) {
	s.accountGen++
	gen := s.accountGen
	if s.accountDebounce != nil {
		s.accountDebounce()
		s.accountDebounce = nil
	}
	if s.accountRecheck != nil {
		s.accountRecheck()
		s.accountRecheck = nil
	}
	cookie := strings.TrimSpace(raw)
	if s.storageLoaded {
		s.saveCookieSecret(cookie)
	}
	if cookie == "" {
		st := accountStatus{kind: accountEmpty}
		if s.running.GetUntracked() {
			st = accountStatus{kind: accountInvalid}
		}
		s.applyAccountStatus(st)
		return
	}
	s.applyAccountStatus(accountStatus{kind: accountChecking, cookie: cookie})
	s.accountDebounce = s.app.AfterFunc(s.opts.AccountDebounce, func() {
		if gen != s.accountGen {
			return
		}
		s.startAccountCheck(gen, cookie)
		s.scheduleAccountRecheck(gen, cookie)
	})
}

func (s *AppState) scheduleAccountRecheck(gen int, cookie string) {
	s.accountRecheck = s.app.AfterFunc(s.opts.AccountRecheck, func() {
		if gen != s.accountGen || s.shutDown {
			return
		}
		s.startAccountCheck(gen, cookie)
		s.scheduleAccountRecheck(gen, cookie)
	})
}

func (s *AppState) startAccountCheck(gen int, cookie string) {
	httpClient := s.opts.HTTPClient
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cl := bili.NewClient(cookie, httpClient)
		info, err := cl.GetSelfInfo(ctx)
		s.app.Post(func() {
			if gen != s.accountGen || strings.TrimSpace(s.cookie.GetUntracked()) != cookie {
				return
			}
			if err != nil {
				prev := s.account.GetUntracked()
				if prev.kind == accountInvalid && prev.cookie == cookie {
					return
				}
				next := accountStatus{kind: accountError, cookie: cookie}
				if prev.cookie == cookie && prev.uid > 0 {
					next.uid = prev.uid
					next.uname = prev.uname
				}
				s.applyAccountStatus(next)
				return
			}
			if !info.LoggedIn {
				s.applyAccountStatus(accountStatus{kind: accountInvalid, cookie: cookie})
				return
			}
			s.applyAccountStatus(accountStatus{kind: accountValid, cookie: cookie, uid: info.UID, uname: info.UName})
		})
	}()
}

func (s *AppState) applyAccountStatus(next accountStatus) {
	s.account.Set(next)
	if !s.running.GetUntracked() {
		return
	}
	switch next.kind {
	case accountEmpty, accountInvalid:
		if !s.autoStopPending {
			s.autoStopPending = true
			s.logWarn("account", "Cookie 已失效，运行已自动停止。")
			s.StopMiner()
		}
	case accountValid:
		if s.runningUID > 0 && next.uid != s.runningUID {
			if !s.autoStopPending {
				s.autoStopPending = true
				s.logWarn("account", "检测到 Cookie 所属账号已变化，运行已自动停止，请重新启动。")
				s.StopMiner()
			}
			return
		}
		if s.activeMiner != nil && next.cookie != s.activeMiner.Config().Cookie {
			s.activeMiner.UpdateCookie(next.cookie)
		}
	}
}

func (s *AppState) markCurrentAccountInvalid() {
	s.accountGen++
	if s.accountDebounce != nil {
		s.accountDebounce()
		s.accountDebounce = nil
	}
	s.account.Set(accountStatus{kind: accountInvalid, cookie: strings.TrimSpace(s.cookie.GetUntracked())})
}

// ---------- Miner Lifecycle ----------

func (s *AppState) buildMinerConfig() (config.MinerConfig, error) {
	rooms, err := config.ParseRoomIDs(s.roomsText.GetUntracked())
	if err != nil {
		return config.MinerConfig{}, err
	}
	cfg := config.MinerConfig{
		Cookie:                   strings.TrimSpace(s.cookie.GetUntracked()),
		RoomIDs:                  rooms,
		ThreadCount:              int(s.threads.GetUntracked()),
		ReconnectDelaySeconds:    int(s.reconnectDelay.GetUntracked()),
		TaskIDs:                  config.ParseTaskIDs(s.taskIDsText.GetUntracked()),
		TaskQueryIntervalSeconds: int(s.taskInterval.GetUntracked()),
		NotifyURLs:               config.ParseNotifyURLs(s.notifyURLsText.GetUntracked()),
		NotifyOnTaskComplete:     !s.disableTaskNotify.GetUntracked(),
	}
	if err := cfg.Validate(); err != nil {
		return config.MinerConfig{}, err
	}
	return cfg, nil
}

// StartMiner validates inputs and account status, then starts the miner engine.
func (s *AppState) StartMiner() {
	if s.running.GetUntracked() || s.stopping.GetUntracked() {
		s.showAlert(locales.AlertRunning(s.app), locales.AlertAlreadyRunning(s.app))
		return
	}
	cfg, err := s.buildMinerConfig()
	if err != nil {
		mobile.PlayHaptic(s.app, mobile.HapticWarning)
		s.showAlert(locales.AlertConfigError(s.app), err.Error())
		return
	}
	acc := s.account.GetUntracked()
	if acc.cookie != cfg.Cookie || acc.kind != accountValid || acc.uid <= 0 {
		mobile.PlayHaptic(s.app, mobile.HapticWarning)
		msg := locales.AlertNeedCookieWait(s.app)
		switch acc.kind {
		case accountChecking:
			msg = locales.AlertCookieChecking(s.app)
		case accountInvalid:
			msg = locales.AlertCookieInvalid(s.app)
		case accountError:
			msg = locales.AlertCookieError(s.app)
		}
		s.showAlert(locales.AlertCannotStart(s.app), msg)
		return
	}

	m := miner.New(cfg, miner.Options{
		HTTPClient:            s.opts.HTTPClient,
		StaggerDelay:          s.opts.StaggerDelay,
		LoginWatchdogInterval: s.opts.LoginWatchdogInterval,
		OnLog: func(entry miner.LogEntry) {
			s.app.Post(func() { s.appendLog(entry) })
		},
		OnTaskProgress: func(progresses []bili.TaskProgress, taskIDs []string) {
			s.app.Post(func() { s.applyTaskProgressSnapshot(progresses, cfg.Cookie, taskIDs) })
		},
		OnLoginInvalidated: func(string) {
			s.app.Post(func() { s.markCurrentAccountInvalid() })
		},
	})
	m.SetVerbose(s.verbose.GetUntracked())

	s.activeMiner = m
	s.running.Set(true)
	s.stopping.Set(false)
	s.runningUID = acc.uid
	s.autoStopPending = false
	s.resetLiveWatchTime()
	s.liveWatchText.Set(locales.WatchTimeZero(s.app))
	s.logInfo("app", "掉宝助手已启动")
	mobile.PlayHaptic(s.app, mobile.HapticSuccess)
	s.toast(ui.ToastSuccess, locales.StatusRunning(s.app), "")

	s.startPollingLoops()

	go func() {
		err := m.Run(context.Background())
		invalidated := m.LoginInvalidated()
		s.app.Post(func() {
			s.stopPollingLoops()
			if s.activeMiner == m {
				s.activeMiner = nil
			}
			s.running.Set(false)
			s.stopping.Set(false)
			s.runningUID = 0
			if err != nil {
				s.logWarn("app", "运行结束: %s", bili.SanitizeError(err))
			}
			if invalidated {
				s.markCurrentAccountInvalid()
			}
		})
	}()
}

// StopMiner requests a graceful shutdown of the active miner.
func (s *AppState) StopMiner() {
	m := s.activeMiner
	if m == nil {
		s.running.Set(false)
		s.stopping.Set(false)
		s.stopPollingLoops()
		return
	}
	s.stopping.Set(true)
	s.stopPollingLoops()
	s.logInfo("app", "正在停止...")
	mobile.PlayHaptic(s.app, mobile.HapticWarning)
	m.Stop()
}

// Shutdown cancels all background tasks during app exit or test cleanup.
func (s *AppState) Shutdown() {
	if s.shutDown {
		return
	}
	s.shutDown = true
	s.CancelQRLogin()
	s.stopPollingLoops()
	if s.accountDebounce != nil {
		s.accountDebounce()
		s.accountDebounce = nil
	}
	if s.accountRecheck != nil {
		s.accountRecheck()
		s.accountRecheck = nil
	}
	if m := s.activeMiner; m != nil {
		m.Stop()
	}
}

func (s *AppState) startPollingLoops() {
	s.stopPollingLoops()
	s.scheduleWatchTimePoll()
	s.scheduleTaskPoll()
}

func (s *AppState) stopPollingLoops() {
	s.watchGen++
	s.watchInFlight = false
	if s.watchPollStop != nil {
		s.watchPollStop()
		s.watchPollStop = nil
	}
	if s.taskPollStop != nil {
		s.taskPollStop()
		s.taskPollStop = nil
	}
}

func (s *AppState) resetLiveWatchTime() {
	s.watchGen++
	s.watchInFlight = false
	s.watchBaselines = make(map[int]int64)
	s.watchRUIDs = make(map[int]int64)
}

func (s *AppState) scheduleWatchTimePoll() {
	if !s.running.GetUntracked() || s.stopping.GetUntracked() || s.shutDown {
		return
	}
	s.RefreshLiveWatchTime()
	s.watchPollStop = s.app.AfterFunc(s.opts.LiveWatchInterval, func() {
		s.scheduleWatchTimePoll()
	})
}

func (s *AppState) scheduleTaskPoll() {
	if !s.running.GetUntracked() || s.stopping.GetUntracked() || s.shutDown {
		return
	}
	s.RefreshTasks(false)
	interval := int(s.taskInterval.GetUntracked())
	if interval < 10 {
		interval = 10
	}
	s.taskPollStop = s.app.AfterFunc(time.Duration(interval)*time.Second, func() {
		s.scheduleTaskPoll()
	})
}

// RefreshLiveWatchTime fetches GuardActive watch times for configured rooms.
func (s *AppState) RefreshLiveWatchTime() {
	cookie := strings.TrimSpace(s.cookie.GetUntracked())
	if cookie == "" {
		s.liveWatchText.Set(locales.WatchTimeWaiting(s.app))
		return
	}
	rooms, err := config.ParseRoomIDs(s.roomsText.GetUntracked())
	if err != nil || len(rooms) == 0 {
		s.liveWatchText.Set(locales.WatchTimeNoRooms(s.app))
		return
	}
	if s.watchInFlight {
		return
	}
	s.watchInFlight = true
	gen := s.watchGen
	knownRUIDs := make(map[int]int64, len(s.watchRUIDs))
	for k, v := range s.watchRUIDs {
		knownRUIDs[k] = v
	}
	httpClient := s.opts.HTTPClient

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cl := bili.NewClient(cookie, httpClient)
		var list []bili.LiveWatchTime
		var errs []string
		for _, roomID := range rooms {
			wt, err := cl.GetLiveWatchTime(ctx, roomID, knownRUIDs[roomID])
			if err != nil {
				errs = append(errs, fmt.Sprintf("房间 %d: %s", roomID, bili.SanitizeError(err)))
				continue
			}
			list = append(list, wt)
		}
		s.app.Post(func() {
			if gen != s.watchGen {
				return
			}
			s.watchInFlight = false
			if len(list) == 0 && len(errs) > 0 {
				s.liveWatchText.Set(locales.WatchTimeError(s.app, strings.Join(errs, "; ")))
				return
			}
			for _, item := range list {
				s.watchRUIDs[item.RoomID] = item.RUID
				if _, ok := s.watchBaselines[item.RoomID]; !ok {
					s.watchBaselines[item.RoomID] = item.WatchTime
				}
			}
			txt := miner.FormatLiveWatchTimeProgress(list, s.watchBaselines)
			if len(errs) > 0 {
				txt += fmt.Sprintf("（部分失败 %d 个房间）", len(errs))
			}
			s.liveWatchText.Set(txt)
		})
	}()
}

// ---------- Task Progress & Auto-Claim ----------

func autoClaimContextKey(cookie string, taskIDs []string) string {
	sum := sha256.Sum256([]byte(cookie))
	return hex.EncodeToString(sum[:8]) + "|" + strings.Join(taskIDs, ",")
}

func (s *AppState) syncAutoClaimCtxLocked(ctxKey string) {
	if s.autoClaimCtxKey == ctxKey {
		return
	}
	s.autoClaimCtxKey = ctxKey
	s.autoClaimHandled = make(map[string]struct{})
	s.autoClaimPending = make(map[string]struct{})
}

func (s *AppState) applyTaskProgressSnapshot(progresses []bili.TaskProgress, cookie string, taskIDs []string) {
	s.tasks.Set(progresses)
	s.taskText.Set(miner.FormatTaskProgress(progresses))
	if !s.autoClaimRewards.GetUntracked() {
		return
	}
	completed, claimed, incomplete := miner.ClassifyAutoClaimTaskIDs(progresses)
	ctxKey := autoClaimContextKey(cookie, taskIDs)
	s.autoClaimMu.Lock()
	s.syncAutoClaimCtxLocked(ctxKey)
	for id := range incomplete {
		delete(s.autoClaimHandled, id)
		delete(s.autoClaimPending, id)
	}
	for id := range claimed {
		delete(s.autoClaimPending, id)
	}
	var trigger []string
	for id := range completed {
		if _, h := s.autoClaimHandled[id]; h {
			continue
		}
		if _, p := s.autoClaimPending[id]; p {
			continue
		}
		s.autoClaimPending[id] = struct{}{}
		trigger = append(trigger, id)
	}
	s.autoClaimMu.Unlock()
	if len(trigger) > 0 {
		s.logInfo("tasks", "检测到 %d 个已完成任务，触发自动领取", len(trigger))
		s.notifyTaskCompleted(trigger[0], locales.TaskProgressTitle(s.app), fmt.Sprintf("%d", len(trigger)))
		s.ClaimRewards(true, trigger, ctxKey)
	}
}

// RefreshTasks fetches task progress from /x/task/totalv2.
func (s *AppState) RefreshTasks(manual bool) {
	cookie := strings.TrimSpace(s.cookie.GetUntracked())
	if cookie == "" {
		if manual {
			s.showAlert(locales.AlertNotice(s.app), locales.AlertNeedCookie(s.app))
		}
		return
	}
	taskIDs := config.ParseTaskIDs(s.taskIDsText.GetUntracked())
	if len(taskIDs) == 0 {
		s.tasks.Set(nil)
		s.taskText.Set(locales.TasksNoIds(s.app))
		return
	}
	if s.taskRefreshBusy {
		s.taskRefreshQueue = true
		if manual {
			s.taskText.Set(locales.TasksQueued(s.app))
		}
		return
	}
	s.taskRefreshBusy = true
	s.tasksRefreshing.Set(true)
	s.taskText.Set(locales.TasksRefreshing(s.app))
	httpClient := s.opts.HTTPClient

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cl := bili.NewClient(cookie, httpClient)
		progresses, err := cl.GetTaskProgress(ctx, taskIDs)
		s.app.Post(func() {
			s.taskRefreshBusy = false
			s.tasksRefreshing.Set(false)
			if err != nil {
				s.logWarn("tasks", "刷新任务失败: %s", bili.SanitizeError(err))
				s.tasks.Set(nil)
				s.taskText.Set(locales.TasksRefreshFailed(s.app, bili.SanitizeError(err)))
			} else {
				s.applyTaskProgressSnapshot(progresses, cookie, taskIDs)
			}
			if s.taskRefreshQueue {
				s.taskRefreshQueue = false
				s.RefreshTasks(false)
			}
		})
	}()
}

// ClaimRewards claims all claimable rewards for the configured task IDs.
func (s *AppState) ClaimRewards(automatic bool, triggerIDs []string, expectedCtxKey string) {
	releasePending := func() {
		if expectedCtxKey == "" || len(triggerIDs) == 0 {
			return
		}
		s.autoClaimMu.Lock()
		if s.autoClaimCtxKey == expectedCtxKey {
			for _, id := range triggerIDs {
				delete(s.autoClaimPending, id)
			}
		}
		s.autoClaimMu.Unlock()
	}

	cookie := strings.TrimSpace(s.cookie.GetUntracked())
	if cookie == "" {
		releasePending()
		if !automatic {
			s.showAlert(locales.AlertNotice(s.app), locales.AlertNeedCookie(s.app))
		}
		return
	}
	taskIDs := config.ParseTaskIDs(s.taskIDsText.GetUntracked())
	if len(taskIDs) == 0 {
		releasePending()
		if !automatic {
			s.showAlert(locales.AlertNotice(s.app), locales.AlertNeedTaskIds(s.app))
		}
		return
	}
	ctxKey := autoClaimContextKey(cookie, taskIDs)
	if automatic && (len(triggerIDs) == 0 || !s.autoClaimRewards.GetUntracked() || expectedCtxKey != ctxKey) {
		releasePending()
		return
	}
	if s.claiming.GetUntracked() {
		if automatic {
			releasePending()
		} else {
			s.taskText.Set(locales.TasksClaimInFlight(s.app))
		}
		return
	}
	s.claiming.Set(true)
	s.tasks.Set(nil)
	if automatic {
		s.taskText.Set(locales.TasksAutoClaiming(s.app))
	} else {
		s.taskText.Set(locales.TasksClaiming(s.app))
	}
	httpClient := s.opts.HTTPClient

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cl := bili.NewClient(cookie, httpClient)
		results := cl.ReceiveAllMissionRewards(ctx, taskIDs)
		text := miner.FormatRewardClaimResults(results)
		if automatic {
			text = "自动领取\n" + text
		}
		s.autoClaimMu.Lock()
		s.syncAutoClaimCtxLocked(ctxKey)
		for _, id := range triggerIDs {
			delete(s.autoClaimPending, id)
		}
		for _, res := range results {
			if res.Success && strings.TrimSpace(res.TaskID) != "" {
				s.autoClaimHandled[strings.TrimSpace(res.TaskID)] = struct{}{}
			}
		}
		s.autoClaimMu.Unlock()

		s.app.Post(func() {
			s.claiming.Set(false)
			s.taskText.Set(text)
			s.logInfo("rewards", "领取奖励结果:\n%s", text)
			mobile.PlayHaptic(s.app, mobile.HapticSuccess)
			s.toast(ui.ToastInfo, locales.ClaimRewardsBtn(s.app), "")
		})
	}()
}

// ---------- Config Load / Save ----------

// LoadConfigDialog opens a file picker to load a JSON configuration file.
func (s *AppState) LoadConfigDialog() {
	s.app.PickFiles(core.PickFilesOptions{
		Types:     []string{"json"},
		TypesName: "JSON Config",
	}, func(files []core.File, err error) {
		if err != nil {
			s.showAlert(locales.AlertLoadFailed(s.app), err.Error())
			return
		}
		if len(files) == 0 {
			return
		}
		path := files[0].Path
		if path == "" {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			s.showAlert(locales.AlertLoadFailed(s.app), err.Error())
			return
		}
		cfg, err := config.DecodeFileConfig(data)
		if err != nil {
			s.showAlert(locales.AlertLoadFailed(s.app), err.Error())
			return
		}
		s.applyFileConfig(cfg)
		s.logInfo("config", "配置已加载: %s", path)
		s.toast(ui.ToastSuccess, locales.AlertConfigLoaded(s.app, path), "")
	})
}

func (s *AppState) applyFileConfig(cfg config.FileConfig) {
	s.app.Batch(func() {
		s.cookie.Set(cfg.Cookie)
		s.roomsText.Set(config.FormatRoomIDs(cfg.RoomIDs))
		s.taskIDsText.Set(strings.Join(cfg.TaskIDs, ","))
		s.notifyURLsText.Set(strings.Join(cfg.NotifyURLs, ","))
		s.threads.Set(float64(cfg.ThreadCount))
		s.reconnectDelay.Set(float64(cfg.ReconnectDelaySeconds))
		s.taskInterval.Set(float64(cfg.TaskQueryIntervalSeconds))
		s.disableTaskNotify.Set(!cfg.NotifyOnTaskComplete)
		s.autoClaimRewards.Set(cfg.AutoClaimRewards)
		s.verbose.Set(cfg.Verbose)
	})
}

// SaveConfigDialog opens a save dialog to export the current configuration as JSON.
func (s *AppState) SaveConfigDialog() {
	mcfg, err := s.buildMinerConfig()
	if err != nil {
		s.showAlert(locales.AlertConfigError(s.app), err.Error())
		return
	}
	fcfg := config.FileConfig{
		Cookie:                   mcfg.Cookie,
		RoomIDs:                  mcfg.RoomIDs,
		ThreadCount:              mcfg.ThreadCount,
		ReconnectDelaySeconds:    mcfg.ReconnectDelaySeconds,
		TaskIDs:                  mcfg.TaskIDs,
		TaskQueryIntervalSeconds: mcfg.TaskQueryIntervalSeconds,
		NotifyURLs:               mcfg.NotifyURLs,
		NotifyOnTaskComplete:     mcfg.NotifyOnTaskComplete,
		AutoClaimRewards:         s.autoClaimRewards.GetUntracked(),
		Verbose:                  s.verbose.GetUntracked(),
	}
	s.app.ChooseSaveDestination(core.SaveOptions{
		Name: "config.json",
		MIME: "application/json",
	}, func(path string, err error) {
		if err != nil {
			s.showAlert(locales.AlertSaveFailed(s.app), err.Error())
			return
		}
		if path == "" {
			return
		}
		if err := config.SaveFile(path, fcfg); err != nil {
			s.showAlert(locales.AlertSaveFailed(s.app), err.Error())
			return
		}
		s.logInfo("config", "配置已保存: %s", path)
		s.toast(ui.ToastSuccess, locales.AlertConfigSaved(s.app, path), "")
	})
}

// ---------- Task Discovery Mode 1 (Pure HTTP) ----------

// AutoFetchTaskIDsMode1 parses task groups from a live room's static HTML over HTTP.
func (s *AppState) AutoFetchTaskIDsMode1() {
	rooms, err := config.ParseRoomIDs(s.roomsText.GetUntracked())
	if err != nil {
		s.showAlert(locales.AlertNotice(s.app), err.Error())
		return
	}
	if len(rooms) == 0 {
		s.showAlert(locales.AlertNotice(s.app), locales.AlertNeedRoomForMode1(s.app))
		return
	}
	if s.mode1Loading.GetUntracked() {
		s.showAlert(locales.AlertNotice(s.app), locales.AlertMode1Running(s.app))
		return
	}
	roomID := rooms[0]
	s.mode1Loading.Set(true)
	httpClient := s.opts.HTTPClient

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		groups, err := bili.FetchLiveTaskGroups(ctx, httpClient, roomID)
		s.app.Post(func() {
			s.mode1Loading.Set(false)
			if err != nil {
				s.logWarn("discovery", "自动获取模式1失败: %s", bili.SanitizeError(err))
				s.showAlert(locales.AlertConfigError(s.app), locales.AlertMode1Failed(s.app))
				return
			}
			if len(groups) == 0 {
				s.showAlert(locales.AlertNotice(s.app), locales.AlertMode1Empty(s.app))
				return
			}
			s.presentTaskGroupSelection(roomID, groups)
		})
	}()
}

func (s *AppState) presentTaskGroupSelection(roomID int, groups []bili.TaskGroup) {
	if roomID > 0 {
		s.roomsText.Set(fmt.Sprintf("%d", roomID))
	}
	defaultIdx := 0
	for i, g := range groups {
		if g.Active {
			defaultIdx = i
			break
		}
	}
	s.groupRoomID.Set(roomID)
	s.groupOptions.Set(groups)
	s.groupChoice.Set(defaultIdx)
	s.groupOpen.Set(true)
}

func (s *AppState) confirmTaskGroup() {
	groups := s.groupOptions.GetUntracked()
	idx := s.groupChoice.GetUntracked()
	s.groupOpen.Set(false)
	if idx < 0 || idx >= len(groups) {
		return
	}
	g := groups[idx]
	if len(g.TaskIDs) == 0 {
		return
	}
	joined := strings.Join(g.TaskIDs, ",")
	s.taskIDsText.Set(joined)
	s.logInfo("discovery", "任务ID获取成功: %s -> %s", g.Label, joined)
	s.toast(ui.ToastSuccess, g.Label, fmt.Sprintf("%d", len(g.TaskIDs)))
}

// ---------- QR Login ----------

// OpenQRLogin opens the QR login dialog and begins generating a QR code.
func (s *AppState) OpenQRLogin() {
	s.qrOpen.Set(true)
	s.StartQRSession()
}

// CancelQRLogin aborts any active QR polling session.
func (s *AppState) CancelQRLogin() {
	s.qrGen++
	if s.qrCancel != nil {
		s.qrCancel()
		s.qrCancel = nil
	}
}

// StartQRSession starts a fresh QR generation and polling loop.
func (s *AppState) StartQRSession() {
	s.CancelQRLogin()
	gen := s.qrGen
	ctx, cancel := context.WithCancel(context.Background())
	s.qrCancel = cancel

	s.qrImage.Set(nil)
	s.qrCanRetry.Set(false)
	s.qrStatusText.Set(locales.QrGenerating(s.app))

	var tr http.RoundTripper
	if s.opts.HTTPClient != nil {
		tr = s.opts.HTTPClient.Transport
	}
	pollInterval := s.opts.QRPollInterval
	maxDuration := s.opts.QRMaxDuration

	go func() {
		cl := bili.NewQRLoginClient(tr)
		challenge, err := cl.Generate(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			s.app.Post(func() {
				if gen != s.qrGen {
					return
				}
				s.qrStatusText.Set(locales.QrFailed(s.app, err.Error()))
				s.qrCanRetry.Set(true)
			})
			return
		}
		img, err := bili.RenderQRRGBA(challenge.URL, 260)
		if err != nil {
			s.app.Post(func() {
				if gen != s.qrGen {
					return
				}
				s.qrStatusText.Set(locales.QrFailed(s.app, err.Error()))
				s.qrCanRetry.Set(true)
			})
			return
		}
		s.app.Post(func() {
			if gen != s.qrGen {
				return
			}
			s.qrImage.Set(img)
			s.qrImageVersion.Set(s.qrImageVersion.GetUntracked() + 1)
			s.qrStatusText.Set(locales.QrScanHint(s.app))
		})

		deadline := time.Now().Add(maxDuration)
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if time.Now().After(deadline) {
					s.app.Post(func() {
						if gen != s.qrGen {
							return
						}
						s.qrStatusText.Set(locales.QrExpired(s.app))
						s.qrCanRetry.Set(true)
					})
					return
				}
				res, err := cl.Poll(ctx, challenge.Key)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					s.app.Post(func() {
						if gen != s.qrGen {
							return
						}
						s.qrStatusText.Set(locales.QrFailed(s.app, err.Error()))
						s.qrCanRetry.Set(true)
					})
					return
				}
				switch res.Status {
				case bili.QRStatusUnscanned:
					continue
				case bili.QRStatusConfirmedPending:
					s.app.Post(func() {
						if gen != s.qrGen {
							return
						}
						s.qrStatusText.Set(locales.QrScannedPending(s.app))
					})
				case bili.QRStatusExpired:
					s.app.Post(func() {
						if gen != s.qrGen {
							return
						}
						s.qrStatusText.Set(locales.QrExpired(s.app))
						s.qrCanRetry.Set(true)
					})
					return
				case bili.QRStatusSuccess:
					s.app.Post(func() {
						if gen != s.qrGen {
							return
						}
						s.cookie.Set(res.Cookie)
						s.logInfo("qr", "扫码登录成功，Cookie 已回填")
						mobile.PlayHaptic(s.app, mobile.HapticSuccess)
						s.toast(ui.ToastSuccess, locales.QrSuccess(s.app), "")
						s.qrOpen.Set(false)
						s.CancelQRLogin()
					})
					return
				}
			}
		}
	}()
}

// ---------- Built-in WebView Helper ----------

// OpenWebHelper opens the embedded WebView dialog for Cookie, Room ID, or Task ID capture.
func (s *AppState) OpenWebHelper(mode webMode) {
	if !s.app.Env().HasWebView() {
		s.showAlert(locales.AlertNotice(s.app), locales.WebUnavailable(s.app))
		return
	}
	startURL := "https://live.bilibili.com/"
	switch mode {
	case webModeCookie:
		startURL = "https://passport.bilibili.com/login"
	case webModeTask:
		if rooms, err := config.ParseRoomIDs(s.roomsText.GetUntracked()); err == nil && len(rooms) > 0 {
			startURL = fmt.Sprintf("https://live.bilibili.com/%d", rooms[0])
		}
	}
	s.webPollGen++
	s.webMode.Set(mode)
	s.webStartURL.Set(startURL)
	s.webURL.Set(startURL)
	s.webStatus.Set("")
	s.webBusy.Set(false)
	s.webOpen.Set(true)
}

func (s *AppState) closeWebHelper() {
	s.webPollGen++
	s.webOpen.Set(false)
	s.webMode.Set(webModeNone)
	s.webBusy.Set(false)
}

func (s *AppState) handleWebNavigation(nav core.WebNavigation) {
	s.webURL.Set(nav.URL)
	s.webCanBack.Set(nav.CanGoBack)
	s.webCanFwd.Set(nav.CanGoForward)
	if !s.webOpen.GetUntracked() {
		return
	}
	switch s.webMode.GetUntracked() {
	case webModeRoom:
		if roomID, ok := config.ExtractRoomIDFromLiveURL(nav.URL); ok {
			s.roomsText.Set(fmt.Sprintf("%d", roomID))
			s.logInfo("webview", "房间号获取成功: %d", roomID)
			s.toast(ui.ToastSuccess, fmt.Sprintf("%d", roomID), "")
			s.closeWebHelper()
		}
	case webModeCookie:
		if !nav.Loading && strings.Contains(nav.URL, "bilibili.com") && !strings.Contains(nav.URL, "passport.bilibili.com/login") {
			s.extractWebCookies(true)
		}
	}
}

func (s *AppState) extractWebCookies(silent bool) {
	if s.webBusy.GetUntracked() {
		return
	}
	s.webBusy.Set(true)
	if !silent {
		s.webStatus.Set(locales.WebExtracting(s.app))
	}
	s.app.WebCookies(core.WebCookieFilter{Domain: "bilibili.com"}, func(cookies []core.WebCookie, err error) {
		s.webBusy.Set(false)
		if err != nil {
			if !silent {
				s.webStatus.Set(err.Error())
			}
			return
		}
		m := make(map[string]string)
		for _, ck := range cookies {
			if ck.Name != "" && ck.Value != "" {
				m[ck.Name] = ck.Value
			}
		}
		if m["SESSDATA"] == "" || m["DedeUserID"] == "" || m["bili_jct"] == "" {
			if !silent {
				s.webStatus.Set(locales.WebNoCookies(s.app))
			}
			return
		}
		ordered := []string{"SESSDATA", "bili_jct", "DedeUserID", "DedeUserID__ckMd5", "buvid3", "b_nut", "sid"}
		var parts []string
		for _, k := range ordered {
			if v := m[k]; v != "" {
				parts = append(parts, k+"="+v)
			}
		}
		s.cookie.Set(strings.Join(parts, "; "))
		s.logInfo("webview", "Cookie 获取成功")
		s.toast(ui.ToastSuccess, locales.CookieLabel(s.app), "")
		s.closeWebHelper()
	})
}

func (s *AppState) parseWebPageTasks() {
	if s.webBusy.GetUntracked() {
		return
	}
	s.webBusy.Set(true)
	s.webStatus.Set(locales.WebExtracting(s.app))
	pageURL := s.webURL.GetUntracked()
	s.webRef.Evaluate("document.documentElement.outerHTML", func(jsonStr string, err error) {
		s.webBusy.Set(false)
		if err != nil {
			s.webStatus.Set(err.Error())
			return
		}
		// Unquote JSON string returned by Evaluate.
		html := unquoteJSONString(jsonStr)
		groups := bili.ExtractBiliLiveTaskGroups(html)
		if len(groups) == 0 {
			s.webStatus.Set(locales.WebNoTasks(s.app))
			return
		}
		roomID, _ := config.ExtractRoomIDFromLiveURL(pageURL)
		s.closeWebHelper()
		s.presentTaskGroupSelection(roomID, groups)
	})
}

func unquoteJSONString(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
		var b strings.Builder
		b.Grow(len(trimmed))
		escaped := false
		for i := 1; i < len(trimmed)-1; i++ {
			ch := trimmed[i]
			if escaped {
				escaped = false
				switch ch {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '"', '\\', '/':
					b.WriteByte(ch)
				case 'u':
					if i+4 < len(trimmed)-1 {
						var r rune
						if _, err := fmt.Sscanf(trimmed[i+1:i+5], "%04x", &r); err == nil {
							b.WriteRune(r)
							i += 4
							continue
						}
					}
					b.WriteByte('u')
				default:
					b.WriteByte(ch)
				}
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			b.WriteByte(ch)
		}
		return b.String()
	}
	return raw
}
