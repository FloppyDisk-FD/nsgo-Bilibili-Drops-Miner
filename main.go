package main

import (
	"runtime"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/locales"
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

const (
	appVersion    = "0.1.0"
	updateChannel = "nsgo"
	repoURL       = "https://github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner"
	releasesURL   = "https://github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/releases/latest"
	issuesURL     = "https://github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/issues"
)

func main() {
	mat := core.WindowMaterialSidebar
	if runtime.GOOS == "windows" {
		mat = core.WindowMaterialMica
	}
	nsgo.Run(App, nsgo.WindowSize(1080, 760), nsgo.WindowMaterial(mat))
}

// App initializes the shared application state, desktop menu, window geometry, and root view.
func App(app *core.Scope) {
	frameStored := core.NewPersisted(app, "window.frame", desktop.WindowFrame{}, core.PersistOptions{})
	maxStored := core.NewPersisted(app, "window.maximized", false, core.PersistOptions{})
	if f := frameStored.GetUntracked(); f.Width > 0 && f.Height > 0 {
		desktop.SetMainWindowFrame(app, f)
	}
	if maxStored.GetUntracked() {
		desktop.SetMainWindowMaximized(app, true)
	}

	state := NewAppState(app, AppOptions{})

	// Persist window geometry on changes.
	app.Effect(func() {
		if !desktop.IsAvailable(app) {
			return
		}
		f := desktop.Frame(app)
		if f.Width >= 400 && f.Height >= 300 {
			_ = frameStored.Set(f)
		}
		_ = maxStored.Set(desktop.Maximized(app))
	})

	// Update native desktop application menu reactively.
	app.Effect(func() {
		if !desktop.IsAvailable(app) {
			return
		}
		running := state.running.Get()
		desktop.SetApplicationMenu(app, []desktop.MenuItem{
			{Label: locales.MenuApp(app), Items: []desktop.MenuItem{
				{Label: locales.MenuAbout(app), OnSelect: func() { state.aboutOpen.Set(true) }},
				{Separator: true},
				{Role: desktop.MenuHide},
				{Role: desktop.MenuHideOthers},
				{Role: desktop.MenuShowAll},
				{Separator: true},
				{Role: desktop.MenuQuit},
			}},
			{Label: locales.MenuFile(app), Items: []desktop.MenuItem{
				{Label: locales.MenuLoadConfig(app), Shortcut: "mod+o", OnSelect: state.LoadConfigDialog},
				{Label: locales.MenuSaveConfig(app), Shortcut: "mod+s", OnSelect: state.SaveConfigDialog},
				{Separator: true},
				{Role: desktop.MenuClose},
			}},
			{Label: locales.MenuEdit(app), Items: []desktop.MenuItem{
				{Role: desktop.MenuUndo},
				{Role: desktop.MenuRedo},
				{Separator: true},
				{Role: desktop.MenuCut},
				{Role: desktop.MenuCopy},
				{Role: desktop.MenuPaste},
				{Role: desktop.MenuSelectAll},
			}},
			{Label: locales.MenuView(app), Items: []desktop.MenuItem{
				{Label: locales.TabMiner(app), Shortcut: "mod+1", OnSelect: func() { state.SelectTab(0) }},
				{Label: locales.TabTasks(app), Shortcut: "mod+2", OnSelect: func() { state.SelectTab(1) }},
				{Label: locales.TabSettings(app), Shortcut: "mod+3", OnSelect: func() { state.SelectTab(2) }},
				{Separator: true},
				{Label: locales.MenuStart(app), Disabled: running, OnSelect: state.StartMiner},
				{Label: locales.MenuStop(app), Disabled: !running, OnSelect: state.StopMiner},
				{Separator: true},
				{Label: locales.MenuRefreshTasks(app), Shortcut: "mod+r", OnSelect: func() { state.RefreshTasks(true) }},
				{Label: locales.MenuClaimRewards(app), OnSelect: func() { state.ClaimRewards(false, nil, "") }},
			}},
			{Label: locales.MenuHelp(app), Items: []desktop.MenuItem{
				{Label: locales.MenuAbout(app), OnSelect: func() { state.aboutOpen.Set(true) }},
			}},
		})
	})

	// Native desktop system tray (macOS menu bar, Windows notification area, Linux StatusNotifierItem).
	if desktop.IsAvailable(app) {
		desktop.NewTray(app, desktop.TrayOptions{
			Tooltip: locales.TrayTooltip(app),
			View: func(cx *core.Scope) core.Node {
				tint := core.RGB(0x111827)
				if cx.Dark() {
					tint = core.RGB(0xF9FAFB)
				}
				return core.View{
					Style: core.Style{
						Width:          core.Pt(18),
						Height:         core.Pt(18),
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
					},
					Children: []core.Node{
						core.Icon{
							SVG:   lucide.Tv(),
							Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: tint},
						},
					},
				}
			},
			OnClick: func() {
				if w := app.MainWindow(); w != nil {
					w.Show()
				}
			},
			Menu: func() []desktop.MenuItem {
				running := state.running.GetUntracked()
				return []desktop.MenuItem{
					{Label: locales.TrayShowWindow(app), OnSelect: func() {
						if w := app.MainWindow(); w != nil {
							w.Show()
						}
					}},
					{Separator: true},
					{Label: locales.MenuStart(app), Disabled: running, OnSelect: state.StartMiner},
					{Label: locales.MenuStop(app), Disabled: !running, OnSelect: state.StopMiner},
					{Label: locales.MenuRefreshTasks(app), OnSelect: func() { state.RefreshTasks(true) }},
					{Separator: true},
					{Role: desktop.MenuQuit},
				}
			},
		})
	}

	// Stop active sessions cleanly before quitting.
	desktop.OnQuitRequest(app, func(q *core.QuitRequest) {
		state.Shutdown()
	})

	nsgo.SetMainView(app, state.Root)
}
