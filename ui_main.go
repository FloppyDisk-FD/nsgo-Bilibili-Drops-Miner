package main

import (
	"fmt"
	"strings"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/bili"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/config"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/miner"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/locales"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/ui"
)

func hStack(style core.Style, children ...core.Node) core.Node {
	s := core.Style{Direction: core.Row, AlignItems: core.AlignCenter}.Merge(style)
	return core.View{Style: s, Children: children}
}

func vStack(style core.Style, children ...core.Node) core.Node {
	return core.View{Style: style, Children: children}
}

func spacer() core.Node {
	return core.View{Style: core.Style{FlexGrow: 1}}
}

// Root builds the authentic platform-native application shell:
// - Windows: WinUI 3 / Fluent Design 2 (Mica backdrop, NavigationView with 3px accent pill, SettingsCards, WinUI controls)
// - Android: Material 3 Expressive / MD3E (Dynamic Color, 10-step shapes, pressed morph + spring physics, LinearWavyProgressIndicator, Connected ButtonGroups, native NavigationBar & Switch)
// - iOS / macOS / Linux: Apple HIG (UITabBar, UINavigationBar, SF Symbols, UISwitch/NSSwitch, sidebar material) & Linux desktop
func (s *AppState) Root(cx *core.Scope) core.Node {
	// Use platform-native controls everywhere available (NSSwitch on macOS, UISwitch on iOS, Material 3 Switch on Android).
	ui.SetAdapt(cx, ui.Adapt{
		Touch:   ui.TouchAuto,
		Compact: ui.CompactAuto,
		System:  ui.SystemOn,
	})

	// Adopt Android Material You wallpaper-derived dynamic colors where available.
	if cx.Env().OS() == core.OSAndroid {
		theme := *core.DefaultTheme()
		theme.Dynamic = true
		cx.SetTheme(&theme)
	}

	// Keyboard shortcuts for desktop/web users (menu takes precedence where shown).
	cx.OnKeyWith("mod+r", core.KeyOptions{YieldsToMenu: true}, func() { s.RefreshTasks(true) })
	cx.OnKeyWith("mod+1", core.KeyOptions{YieldsToMenu: true}, func() { s.SelectTab(0) })
	cx.OnKeyWith("mod+2", core.KeyOptions{YieldsToMenu: true}, func() { s.SelectTab(1) })
	cx.OnKeyWith("mod+3", core.KeyOptions{YieldsToMenu: true}, func() { s.SelectTab(2) })

	var body core.Node
	switch cx.Env().OS() {
	case core.OSWindows:
		body = s.buildWinUIShell(cx)
	case core.OSAndroid:
		body = s.buildMD3Shell(cx)
	default:
		body = s.buildAppleOrLinuxShell(cx)
	}

	return core.View{
		Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		Children: []core.Node{
			body,
			s.buildQRLoginDialog(cx),
			s.buildWebHelperDialog(cx),
			s.buildGroupPickerDialog(cx),
			s.buildAboutDialog(cx),
			ui.Toasts{Toaster: s.toaster, Placement: ui.ToastBottomEnd},
		},
	}
}

func (s *AppState) buildAppleOrLinuxShell(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	tabs := []ui.ShellTab{
		{
			TextFunc:      func() string { return locales.TabMiner(cx) },
			SystemIcon:    "play.circle",
			Icon:          lucide.Play,
			TestID:        "tab-miner",
			SectionTestID: "section-miner",
			Content:       s.buildMinerTab,
		},
		{
			TextFunc:      func() string { return locales.TabTasks(cx) },
			SystemIcon:    "gift",
			Icon:          lucide.Gift,
			TestID:        "tab-tasks",
			SectionTestID: "section-tasks",
			Badge: func() mobile.TabBadge {
				if s.running.Get() {
					return mobile.TabBadge{Dot: true}
				}
				return mobile.TabBadge{}
			},
			Content: s.buildTasksTab,
		},
		{
			TextFunc:      func() string { return locales.TabSettings(cx) },
			SystemIcon:    "gearshape",
			Icon:          lucide.Settings,
			TestID:        "tab-settings",
			SectionTestID: "section-settings",
			Content:       s.buildSettingsTab,
		},
	}

	shell := ui.TabShell{
		TestID:    "main-tabs",
		LabelFunc: func() string { return locales.NavTabsLabel(cx) },
		Selected:  s.activeTab.Get,
		OnChange:  s.SelectTab,
		Tabs:      tabs,
		Widths: []ui.TabShellWidth{
			{MinWidth: 600, Form: ui.TabShellBar, Edge: mobile.TabBarLeading},
			{MinWidth: 1000, Form: ui.TabShellSidebar},
		},
		SidebarFooter: []core.Node{
			vStack(
				core.Style{Gap: 6, Padding: core.Symmetric(8, 12)},
				s.buildAccountBadge(cx),
				s.buildRunStatusBadge(cx),
			),
		},
	}

	return core.View{
		Style:     core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		StyleFunc: func() core.Style { return core.Style{Background: colors.Background(), Color: colors.Text()} },
		Children:  []core.Node{shell},
	}
}

func (s *AppState) buildAccountBadge(cx *core.Scope) core.Node {
	return ui.Badge{
		TextFunc: func() string { return s.accountBadgeText(cx) },
		VariantFunc: func() ui.BadgeVariant {
			switch s.account.Get().kind {
			case accountValid:
				return ui.BadgeSuccess
			case accountInvalid:
				return ui.BadgeDanger
			case accountChecking, accountError:
				return ui.BadgeWarn
			default:
				return ui.BadgeNeutral
			}
		},
		TestID: "account-badge",
	}
}

func (s *AppState) buildRunStatusBadge(cx *core.Scope) core.Node {
	return core.Show{
		When: func() bool { return s.running.Get() || s.stopping.Get() },
		Then: func(cx *core.Scope) core.Node {
			return ui.Badge{
				TextFunc: func() string {
					if s.stopping.Get() {
						return locales.StatusStopping(cx)
					}
					return locales.StatusRunning(cx)
				},
				VariantFunc: func() ui.BadgeVariant {
					if s.stopping.Get() {
						return ui.BadgeWarn
					}
					return ui.BadgeAccent
				},
				TestID: "run-status-badge",
			}
		},
	}
}

func (s *AppState) accountBadgeText(cx *core.Scope) string {
	acc := s.account.Get()
	switch acc.kind {
	case accountChecking:
		return locales.AccountChecking(cx)
	case accountValid:
		if strings.TrimSpace(acc.uname) != "" {
			return locales.AccountValid(cx, acc.uname)
		}
		return locales.AccountValidUid(cx, fmt.Sprintf("%d", acc.uid))
	case accountInvalid:
		return locales.AccountInvalid(cx)
	case accountError:
		if acc.uid > 0 {
			name := acc.uname
			if name == "" {
				name = fmt.Sprintf("UID %d", acc.uid)
			}
			return locales.AccountErrorWithName(cx, name)
		}
		return locales.AccountError(cx)
	default:
		return locales.AccountEmpty(cx)
	}
}

func (s *AppState) navPage(cx *core.Scope, routeKey string, titleFunc func() string, trailing []core.Node, symbols func() []core.HeaderSymbol, body func(cx *core.Scope) []core.Node) core.Node {
	nav := base.NewNav(cx, routeKey)
	return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, _ string, _ func() int) base.NavPage {
		var scroll core.Ref
		return ui.NavPage(cx, base.NavPage{
			TitleFunc:        titleFunc,
			HeaderLargeTitle: true,
			Children: []core.Node{
				core.Scroll{
					Ref:   &scroll,
					Style: core.Style{FlexGrow: 1},
					Children: []core.Node{
						core.View{
							Style: core.Style{Gap: 14, Padding: core.Edges{Top: 14, Left: 16, Right: 16}},
							StyleFunc: func() core.Style {
								return core.Style{Padding: core.Edges{Top: 14, Left: 16, Right: 16, Bottom: ui.TabBarInset(cx) + 20}}
							},
							Children: body(cx),
						},
					},
				},
			},
		}, ui.NavHeader{
			Scroll:   &scroll,
			Trailing: trailing,
			Symbols:  symbols,
		})
	})
}

func (s *AppState) buildMinerTab(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	aboutBtn := ui.IconButton{
		Icon:      lucide.Info,
		LabelFunc: func() string { return locales.About(cx) },
		TestID:    "about-btn",
		OnPress:   func() { s.aboutOpen.Set(true) },
	}
	return s.navPage(
		cx,
		"miner",
		func() string { return locales.AppTitle(cx) },
		[]core.Node{aboutBtn},
		func() []core.HeaderSymbol { return []core.HeaderSymbol{{Name: "info.circle", Label: locales.About(cx)}} },
		func(cx *core.Scope) []core.Node {
			return []core.Node{
				// Account & Rooms grouped native FormSection
				ui.FormSection{
					TitleFunc: func() string { return locales.SectionAccount(cx) },
					Children: []core.Node{
						ui.FormRow{
							Icon:      lucide.User,
							TitleFunc: func() string { return s.accountBadgeText(cx) },
							Control: hStack(
								core.Style{Gap: 6},
								s.buildAccountBadge(cx),
								s.buildRunStatusBadge(cx),
							),
						},
						ui.FormRow{
							Icon:      lucide.Key,
							TitleFunc: func() string { return locales.CookieLabel(cx) },
							Below: hStack(
								core.Style{Gap: 8, Wrap: core.Wrap, Margin: core.Edges{Top: 6}},
								core.View{
									Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(160)},
									Children: []core.Node{
										core.Show{
											When: s.cookieVisible.Get,
											Then: func(cx *core.Scope) core.Node {
												return ui.Input{
													Value:           s.cookie.Get,
													OnChange:        s.cookie.Set,
													PlaceholderFunc: func() string { return locales.CookiePlaceholder(cx) },
													LabelFunc:       func() string { return locales.CookieLabel(cx) },
													Masked:          false,
													TestID:          "cookie-input",
												}
											},
											Else: func(cx *core.Scope) core.Node {
												return ui.Input{
													Value:           s.cookie.Get,
													OnChange:        s.cookie.Set,
													PlaceholderFunc: func() string { return locales.CookiePlaceholder(cx) },
													LabelFunc:       func() string { return locales.CookieLabel(cx) },
													Masked:          true,
													TestID:          "cookie-input",
												}
											},
										},
									},
								},
								ui.IconButton{
									Icon: func() *core.SVG {
										if s.cookieVisible.Get() {
											return lucide.EyeOff()
										}
										return lucide.Eye()
									},
									LabelFunc: func() string {
										if s.cookieVisible.Get() {
											return locales.CookieHide(cx)
										}
										return locales.CookieShow(cx)
									},
									TestID:  "cookie-toggle-vis",
									OnPress: func() { s.cookieVisible.Set(!s.cookieVisible.GetUntracked()) },
								},
								ui.Button{
									TextFunc: func() string { return locales.QrLogin(cx) },
									Variant:  ui.ButtonTinted,
									Icon:     lucide.QrCode,
									TestID:   "qr-login-btn",
									OnPress:  s.OpenQRLogin,
								},
								ui.Button{
									TextFunc: func() string { return locales.AutoFetch(cx) },
									Variant:  ui.ButtonSecondary,
									Icon:     lucide.Globe,
									TestID:   "cookie-auto-btn",
									OnPress:  func() { s.OpenWebHelper(webModeCookie) },
								},
							),
						},
						ui.FormRow{
							Icon:      lucide.Tv,
							TitleFunc: func() string { return locales.RoomsLabel(cx) },
							Below: hStack(
								core.Style{Gap: 8, Wrap: core.Wrap, Margin: core.Edges{Top: 6}},
								core.View{
									Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(160)},
									Children: []core.Node{
										ui.Input{
											Value:           s.roomsText.Get,
											OnChange:        s.roomsText.Set,
											PlaceholderFunc: func() string { return locales.RoomsPlaceholder(cx) },
											LabelFunc:       func() string { return locales.RoomsLabel(cx) },
											TestID:          "rooms-input",
										},
									},
								},
								ui.Button{
									TextFunc: func() string { return locales.AutoFetch(cx) },
									Variant:  ui.ButtonSecondary,
									Icon:     lucide.Globe,
									TestID:   "room-auto-btn",
									OnPress:  func() { s.OpenWebHelper(webModeRoom) },
								},
							),
						},
						ui.FormRow{
							Icon:      lucide.Gift,
							TitleFunc: func() string { return locales.TaskIdsLabel(cx) },
							Below: hStack(
								core.Style{Gap: 8, Wrap: core.Wrap, Margin: core.Edges{Top: 6}},
								core.View{
									Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(160)},
									Children: []core.Node{
										ui.Input{
											Value:           s.taskIDsText.Get,
											OnChange:        s.taskIDsText.Set,
											PlaceholderFunc: func() string { return locales.TaskIdsPlaceholder(cx) },
											LabelFunc:       func() string { return locales.TaskIdsLabel(cx) },
											TestID:          "task-ids-input",
										},
									},
								},
								ui.Button{
									TextFunc: func() string { return locales.TaskMode1(cx) },
									Variant:  ui.ButtonTinted,
									Busy:     s.mode1Loading.Get,
									TestID:   "task-mode1-btn",
									OnPress:  s.AutoFetchTaskIDsMode1,
								},
								ui.Button{
									TextFunc: func() string { return locales.TaskMode2(cx) },
									Variant:  ui.ButtonSecondary,
									Icon:     lucide.Globe,
									TestID:   "task-mode2-btn",
									OnPress:  func() { s.OpenWebHelper(webModeTask) },
								},
							),
						},
						ui.FormRow{
							Icon:      lucide.Bell,
							TitleFunc: func() string { return locales.NotifyUrlsLabel(cx) },
							Below: core.View{
								Style: core.Style{Margin: core.Edges{Top: 6}},
								Children: []core.Node{
									ui.Input{
										Value:           s.notifyURLsText.Get,
										OnChange:        s.notifyURLsText.Set,
										PlaceholderFunc: func() string { return locales.NotifyUrlsPlaceholder(cx) },
										LabelFunc:       func() string { return locales.NotifyUrlsLabel(cx) },
										TestID:          "notify-urls-input",
									},
								},
							},
						},
					},
				},
				// Run Control FormSection
				ui.FormSection{
					TitleFunc: func() string { return locales.SectionControl(cx) },
					Children: []core.Node{
						core.View{
							Style: core.Style{Padding: core.All(12), Gap: 10},
							Children: []core.Node{
								hStack(
									core.Style{Gap: 8, Wrap: core.Wrap},
									ui.Button{
										TextFunc: func() string { return locales.StartBtn(cx) },
										Variant:  ui.ButtonPrimary,
										Icon:     lucide.Play,
										Disabled: func() bool { return s.running.Get() || s.stopping.Get() },
										TestID:   "start-btn",
										OnPress:  s.StartMiner,
									},
									ui.Button{
										TextFunc: func() string { return locales.StopBtn(cx) },
										Variant:  ui.ButtonDanger,
										Icon:     lucide.Square,
										Disabled: func() bool { return !s.running.Get() && !s.stopping.Get() },
										Busy:     s.stopping.Get,
										TestID:   "stop-btn",
										OnPress:  s.StopMiner,
									},
									spacer(),
									core.Show{
										When: func() bool { return s.liveWatchText.Get() != "" },
										Then: func(cx *core.Scope) core.Node {
											return core.Text{
												ContentFunc: s.liveWatchText.Get,
												Style:       ui.TypeCaption,
												StyleFunc:   func() core.Style { return core.Style{Color: colors.Muted()} },
												TestID:      "live-watch-time",
											}
										},
									},
								),
								core.Show{
									When: s.running.Get,
									Then: func(cx *core.Scope) core.Node {
										return ui.Progress{
											Indeterminate: func() bool { return true },
											LabelFunc:     func() string { return locales.StatusRunning(cx) },
											TestID:        "miner-progress",
										}
									},
								},
							},
						},
					},
				},
				// Live task summary preview on Miner tab so progress is immediately visible while running.
				core.Show{
					When: func() bool { return len(s.tasks.Get()) > 0 },
					Then: func(cx *core.Scope) core.Node {
						return ui.FormSection{
							TitleFunc: func() string { return locales.TaskProgressTitle(cx) },
							Children: []core.Node{
								core.View{
									Style: core.Style{Padding: core.All(10), Gap: 8},
									Children: []core.Node{
										core.Each(
											s.tasks.Get,
											func(t bili.TaskProgress) string { return t.TaskID + ":" + t.TaskName },
											func(cx *core.Scope, item func() bili.TaskProgress, _ func() int) core.Node {
												return s.buildTaskItem(cx, item)
											},
										),
									},
								},
							},
						}
					},
				},
			}
		},
	)
}

func (s *AppState) buildTasksTab(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	headerClaim := ui.IconButton{
		Icon:      lucide.Gift,
		LabelFunc: func() string { return locales.ClaimRewardsBtn(cx) },
		TestID:    "header-claim-btn",
		OnPress:   func() { s.ClaimRewards(false, nil, "") },
	}
	headerRefresh := ui.IconButton{
		Icon:      lucide.RefreshCw,
		LabelFunc: func() string { return locales.RefreshTasksBtn(cx) },
		TestID:    "header-refresh-btn",
		OnPress:   func() { s.RefreshTasks(true) },
	}
	return s.navPage(
		cx,
		"tasks",
		func() string { return locales.TaskProgressTitle(cx) },
		[]core.Node{headerClaim, headerRefresh},
		func() []core.HeaderSymbol {
			return []core.HeaderSymbol{
				{Name: "gift", Label: locales.ClaimRewardsBtn(cx)},
				{Name: "arrow.clockwise", Label: locales.RefreshTasksBtn(cx)},
			}
		},
		func(cx *core.Scope) []core.Node {
			return []core.Node{
				ui.FormSection{
					TitleFunc: func() string { return locales.SectionRewards(cx) },
					Children: []core.Node{
						ui.FormRow{
							Icon:       lucide.Gift,
							TitleFunc:  func() string { return locales.AutoClaimLabel(cx) },
							DetailFunc: func() string { return locales.AutoClaimHint(cx) },
							Control: ui.Switch{
								Checked: s.autoClaimRewards.Get,
								OnChange: func(on bool) {
									s.autoClaimRewards.Set(on)
									mobile.PlayHaptic(s.app, mobile.HapticSelection)
								},
								LabelFunc: func() string { return locales.AutoClaimLabel(cx) },
								TestID:    "auto-claim-switch",
							},
						},
						core.View{
							Style: core.Style{Padding: core.All(12), Gap: 8},
							Children: []core.Node{
								hStack(
									core.Style{Gap: 8, Wrap: core.Wrap},
									ui.Button{
										TextFunc: func() string { return locales.ClaimRewardsBtn(cx) },
										Variant:  ui.ButtonTinted,
										Icon:     lucide.Gift,
										Busy:     s.claiming.Get,
										TestID:   "claim-rewards-btn",
										OnPress:  func() { s.ClaimRewards(false, nil, "") },
									},
									ui.Button{
										TextFunc: func() string { return locales.RefreshTasksBtn(cx) },
										Variant:  ui.ButtonOutline,
										Icon:     lucide.RefreshCw,
										Busy:     s.tasksRefreshing.Get,
										TestID:   "refresh-tasks-btn",
										OnPress:  func() { s.RefreshTasks(true) },
									},
								),
								core.Show{
									When: func() bool { return s.liveWatchText.Get() != "" },
									Then: func(cx *core.Scope) core.Node {
										return core.Text{
											ContentFunc: s.liveWatchText.Get,
											Style:       ui.TypeCaption,
											StyleFunc:   func() core.Style { return core.Style{Color: colors.Muted()} },
										}
									},
								},
							},
						},
					},
				},
				core.Show{
					When: func() bool { return len(s.tasks.Get()) > 0 },
					Then: func(cx *core.Scope) core.Node {
						return vStack(
							core.Style{Gap: 8},
							core.Each(
								s.tasks.Get,
								func(t bili.TaskProgress) string { return t.TaskID + ":" + t.TaskName },
								func(cx *core.Scope, item func() bili.TaskProgress, _ func() int) core.Node {
									return s.buildTaskItem(cx, item)
								},
							),
						)
					},
					Else: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{
								Padding:      core.All(14),
								CornerRadius: ui.RadiusCard,
								MinHeight:    core.Pt(120),
							},
							StyleFunc: func() core.Style { return core.Style{Background: colors.Inset()} },
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										if txt := s.taskText.Get(); txt != "" {
											return txt
										}
										return locales.TasksEmptyHint(cx)
									},
									Style:     core.Style{FontSize: 12, LineHeight: 18, FontFamily: "monospace"},
									StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
									TestID:    "task-progress-text",
								},
							},
						}
					},
				},
			}
		},
	)
}

func (s *AppState) buildSettingsTab(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return s.navPage(
		cx,
		"settings",
		func() string { return locales.TabSettings(cx) },
		nil,
		nil,
		func(cx *core.Scope) []core.Node {
			return []core.Node{
				ui.FormSection{
					TitleFunc: func() string { return locales.SectionParams(cx) },
					Children: []core.Node{
						ui.FormRow{
							Icon:      lucide.SlidersHorizontal,
							TitleFunc: func() string { return locales.ThreadsLabel(cx) },
							Control: ui.NumberInput{
								Value:     s.threads.Get,
								OnChange:  s.threads.Set,
								Min:       1,
								Max:       float64(config.MaxThreadCount),
								Step:      1,
								LabelFunc: func() string { return locales.ThreadsLabel(cx) },
								TestID:    "threads-input",
								Style:     core.Style{Width: core.Pt(110)},
							},
						},
						ui.FormRow{
							TitleFunc: func() string { return locales.ReconnectDelayLabel(cx) },
							Control: ui.NumberInput{
								Value:     s.reconnectDelay.Get,
								OnChange:  s.reconnectDelay.Set,
								Min:       1,
								Max:       300,
								Step:      1,
								LabelFunc: func() string { return locales.ReconnectDelayLabel(cx) },
								TestID:    "reconnect-input",
								Style:     core.Style{Width: core.Pt(110)},
							},
						},
						ui.FormRow{
							TitleFunc: func() string { return locales.TaskIntervalLabel(cx) },
							Control: ui.NumberInput{
								Value:     s.taskInterval.Get,
								OnChange:  s.taskInterval.Set,
								Min:       10,
								Max:       600,
								Step:      1,
								LabelFunc: func() string { return locales.TaskIntervalLabel(cx) },
								TestID:    "task-interval-input",
								Style:     core.Style{Width: core.Pt(110)},
							},
						},
						ui.FormRow{
							Icon:      lucide.Terminal,
							TitleFunc: func() string { return locales.VerboseLabel(cx) },
							Control: ui.Switch{
								Checked: s.verbose.Get,
								OnChange: func(on bool) {
									s.verbose.Set(on)
									mobile.PlayHaptic(s.app, mobile.HapticSelection)
								},
								LabelFunc: func() string { return locales.VerboseLabel(cx) },
								TestID:    "verbose-switch",
							},
						},
						ui.FormRow{
							Icon:      lucide.Bell,
							TitleFunc: func() string { return locales.DisableTaskNotifyLabel(cx) },
							Control: ui.Switch{
								Checked: s.disableTaskNotify.Get,
								OnChange: func(on bool) {
									s.disableTaskNotify.Set(on)
									mobile.PlayHaptic(s.app, mobile.HapticSelection)
								},
								LabelFunc: func() string { return locales.DisableTaskNotifyLabel(cx) },
								TestID:    "disable-notify-switch",
							},
						},
					},
				},
				ui.FormSection{
					TitleFunc: func() string { return locales.SectionConfig(cx) },
					Children: []core.Node{
						ui.FormRow{
							Icon:      lucide.FolderOpen,
							TitleFunc: func() string { return locales.LoadConfigBtn(cx) },
							TestID:    "load-config-btn",
							OnPress:   s.LoadConfigDialog,
						},
						ui.FormRow{
							Icon:      lucide.Save,
							TitleFunc: func() string { return locales.SaveConfigBtn(cx) },
							TestID:    "save-config-btn",
							OnPress:   s.SaveConfigDialog,
						},
					},
				},
				ui.FormSection{
					TitleFunc: func() string { return locales.SectionLogs(cx) },
					Children: []core.Node{
						ui.FormRow{
							Icon:      lucide.Trash,
							TitleFunc: func() string { return locales.ClearLogsBtn(cx) },
							Variant:   ui.FormRowDanger,
							TestID:    "clear-logs-btn",
							OnPress:   s.ClearLogs,
						},
						core.View{
							Style:     core.Style{Padding: core.All(12), MaxHeight: core.Pt(260), Overflow: core.Hidden},
							StyleFunc: func() core.Style { return core.Style{Background: colors.Inset()} },
							Children: []core.Node{
								core.Scroll{
									Style: core.Style{FlexGrow: 1, MaxHeight: core.Pt(236)},
									Children: []core.Node{
										core.Text{
											ContentFunc: func() string {
												_ = s.logVersion.Get()
												lines := s.logs.Get()
												if len(lines) == 0 {
													return locales.LogEmpty(cx)
												}
												return strings.Join(lines, "\n")
											},
											Style:     core.Style{FontSize: 11, LineHeight: 16, FontFamily: "monospace"},
											StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
											TestID:    "log-content",
										},
									},
								},
							},
						},
					},
				},
			}
		},
	)
}

func (s *AppState) buildTaskItem(cx *core.Scope, get func() bili.TaskProgress) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{
			Padding:      core.All(10),
			CornerRadius: 8,
			Gap:          6,
			BorderWidth:  1,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Inset(), BorderColor: colors.Border()}
		},
		Children: []core.Node{
			hStack(
				core.Style{AlignItems: core.AlignCenter, Gap: 8},
				core.Text{
					ContentFunc: func() string { return get().TaskName },
					Style:       ui.TypeBody.Merge(core.Style{FontWeight: core.FontWeightMedium, FlexGrow: 1}),
				},
				core.Text{
					ContentFunc: func() string {
						t := get()
						return locales.TaskCountLabel(cx, formatNum(t.CurValue), formatNum(t.LimitValue))
					},
					Style:     ui.TypeCaption,
					StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
				},
				ui.Badge{
					TextFunc: func() string {
						t := get()
						if t.Status == 6 {
							return locales.StatusClaimed(cx)
						}
						if t.IsCompleted() {
							return locales.StatusDone(cx)
						}
						return fmt.Sprintf("%d%%", miner.ProgressPercent(t.CurValue, t.LimitValue))
					},
					VariantFunc: func() ui.BadgeVariant {
						t := get()
						if t.Status == 6 || t.IsCompleted() {
							return ui.BadgeSuccess
						}
						return ui.BadgeAccent
					},
				},
			),
			ui.Progress{
				Value: func() float32 {
					t := get()
					return float32(miner.ProgressPercent(t.CurValue, t.LimitValue))
				},
				LabelFunc: func() string { return get().TaskName },
			},
			core.Show{
				When: func() bool { return len(get().CheckPoints) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return vStack(
						core.Style{Gap: 4, Padding: core.Edges{Left: 10, Top: 4}},
						core.Each(
							func() []bili.TaskCheckpointProgress { return get().CheckPoints },
							func(cp bili.TaskCheckpointProgress) string { return cp.SID },
							func(cx *core.Scope, cp func() bili.TaskCheckpointProgress, _ func() int) core.Node {
								return hStack(
									core.Style{Gap: 8, AlignItems: core.AlignCenter},
									core.Text{
										ContentFunc: func() string {
											c := cp()
											name := c.Alias
											if name == "" {
												name = c.SID
											}
											if c.AwardName != "" {
												return fmt.Sprintf("- %s (%s)", name, c.AwardName)
											}
											return "- " + name
										},
										Style:     ui.TypeCaption.Merge(core.Style{FlexGrow: 1}),
										StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
									},
									core.Text{
										ContentFunc: func() string {
											c := cp()
											return locales.TaskCountLabel(cx, formatNum(c.CurValue), formatNum(c.LimitValue))
										},
										Style:     ui.TypeCaption,
										StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
									},
									ui.Badge{
										TextFunc: func() string {
											c := cp()
											if c.Status == 6 {
												return locales.StatusClaimed(cx)
											}
											if c.IsCompleted() {
												return locales.StatusDone(cx)
											}
											return fmt.Sprintf("%d%%", miner.ProgressPercent(c.CurValue, c.LimitValue))
										},
										VariantFunc: func() ui.BadgeVariant {
											c := cp()
											if c.Status == 6 || c.IsCompleted() {
												return ui.BadgeSuccess
											}
											return ui.BadgeNeutral
										},
									},
								)
							},
						),
					)
				},
			},
		},
	}
}

func checkpointDisplayName(c bili.TaskCheckpointProgress) string {
	name := c.Alias
	if name == "" {
		name = c.SID
	}
	if c.AwardName != "" {
		return fmt.Sprintf("- %s (%s)", name, c.AwardName)
	}
	return "- " + name
}

func formatNum(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%g", v)
}
