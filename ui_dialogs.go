package main

import (
	"fmt"
	"strings"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/locales"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func (s *AppState) buildQRLoginDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return ui.Dialog{
		Open: s.qrOpen.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			s.qrOpen.Set(open)
			if !open {
				s.CancelQRLogin()
			}
		},
		TitleFunc: func() string { return locales.QrDialogTitle(cx) },
		TestID:    "qr-dialog",
		Style:     core.Style{Width: core.Pt(360)},
		Children: []core.Node{
			vStack(
				core.Style{AlignItems: core.AlignCenter, Gap: 12, Padding: core.Symmetric(6, 0)},
				core.View{
					Style: core.Style{
						Width:          core.Pt(268),
						Height:         core.Pt(268),
						CornerRadius:   10,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Background:     core.RGB(0xFFFFFF),
						Padding:        core.All(4),
					},
					Children: []core.Node{
						core.Show{
							When: func() bool { return s.qrImage.Get() != nil },
							Then: func(cx *core.Scope) core.Node {
								return core.Image{
									SourceFunc: func() core.ImageSource {
										return core.ImageSource{
											Pixels:  s.qrImage.Get(),
											Version: s.qrImageVersion.Get(),
										}
									},
									Sampling: core.ImageSamplingNearest,
									Style:    core.Style{Width: core.Pt(260), Height: core.Pt(260)},
									Label:    locales.QrDialogTitle(cx),
									TestID:   "qr-image",
								}
							},
							Else: func(cx *core.Scope) core.Node {
								return ui.Spinner{Size: 36}
							},
						},
					},
				},
				core.Text{
					ContentFunc: s.qrStatusText.Get,
					Style:       ui.TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter}),
					StyleFunc:   func() core.Style { return core.Style{Color: colors.Muted()} },
					TestID:      "qr-status",
				},
			),
		},
		Footer: []core.Node{
			ui.Button{
				TextFunc: func() string { return locales.AlertCancel(cx) },
				Variant:  ui.ButtonOutline,
				TestID:   "qr-cancel-btn",
				OnPress: func() {
					s.CancelQRLogin()
					s.qrOpen.Set(false)
				},
			},
			ui.Button{
				TextFunc: func() string { return locales.QrRetry(cx) },
				Variant:  ui.ButtonPrimary,
				Disabled: func() bool { return !s.qrCanRetry.Get() },
				TestID:   "qr-retry-btn",
				OnPress:  s.StartQRSession,
			},
		},
	}
}

func (s *AppState) buildWebHelperDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return ui.Dialog{
		Open: s.webOpen.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				s.closeWebHelper()
			}
		},
		TitleFunc: func() string {
			switch s.webMode.Get() {
			case webModeCookie:
				return locales.WebDialogTitleCookie(cx)
			case webModeRoom:
				return locales.WebDialogTitleRoom(cx)
			case webModeTask:
				return locales.WebDialogTitleTask(cx)
			default:
				return locales.AutoFetch(cx)
			}
		},
		DescriptionFunc: func() string {
			switch s.webMode.Get() {
			case webModeCookie:
				return locales.WebHintCookie(cx)
			case webModeRoom:
				return locales.WebHintRoom(cx)
			case webModeTask:
				return locales.WebHintTask(cx)
			default:
				return ""
			}
		},
		TestID: "web-helper-dialog",
		Style:  core.Style{Width: core.Pt(860)},
		Children: []core.Node{
			vStack(
				core.Style{Gap: 8},
				hStack(
					core.Style{Gap: 6, AlignItems: core.AlignCenter},
					ui.IconButton{
						Icon:      lucide.ArrowLeft,
						LabelFunc: func() string { return locales.WebBack(cx) },
						Disabled:  func() bool { return !s.webCanBack.Get() },
						OnPress:   func() { s.webRef.GoBack() },
					},
					ui.IconButton{
						Icon:      lucide.ArrowRight,
						LabelFunc: func() string { return locales.WebForward(cx) },
						Disabled:  func() bool { return !s.webCanFwd.Get() },
						OnPress:   func() { s.webRef.GoForward() },
					},
					ui.IconButton{
						Icon:      lucide.RotateCw,
						LabelFunc: func() string { return locales.WebReload(cx) },
						OnPress:   func() { s.webRef.Reload() },
					},
					core.Text{
						ContentFunc: s.webURL.Get,
						Style:       ui.TypeCaption.Merge(core.Style{FlexGrow: 1}),
						StyleFunc:   func() core.Style { return core.Style{Color: colors.Muted()} },
					},
				),
				core.Show{
					When: s.webOpen.Get,
					Then: func(cx *core.Scope) core.Node {
						return core.WebView{
							Ref:        s.webRef,
							SourceFunc: func() core.WebSource { return core.WebSrc(s.webStartURL.Get()) },
							Style: core.Style{
								Width:        core.Pct(100),
								Height:       core.Pt(460),
								CornerRadius: 8,
								BorderWidth:  1,
							},
							StyleFunc: func() core.Style {
								return core.Style{BorderColor: colors.Border()}
							},
							OnLoadStart:             s.handleWebNavigation,
							OnLoad:                  s.handleWebNavigation,
							OnNavigationStateChange: s.handleWebNavigation,
							OnError: func(err error) {
								if err != nil {
									s.webStatus.Set(err.Error())
								}
							},
							TestID: "helper-webview",
						}
					},
				},
				core.Show{
					When: func() bool { return s.webStatus.Get() != "" },
					Then: func(cx *core.Scope) core.Node {
						return core.Text{
							ContentFunc: s.webStatus.Get,
							Style:       ui.TypeCaption,
							StyleFunc:   func() core.Style { return core.Style{Color: colors.Warn()} },
						}
					},
				},
			),
		},
		Footer: []core.Node{
			ui.Button{
				TextFunc: func() string { return locales.AlertClose(cx) },
				Variant:  ui.ButtonOutline,
				OnPress:  s.closeWebHelper,
			},
			core.Show{
				When: func() bool { return s.webMode.Get() == webModeCookie },
				Then: func(cx *core.Scope) core.Node {
					return ui.Button{
						TextFunc: func() string { return locales.WebExtractCookie(cx) },
						Variant:  ui.ButtonPrimary,
						Busy:     s.webBusy.Get,
						OnPress:  func() { s.extractWebCookies(false) },
					}
				},
			},
			core.Show{
				When: func() bool { return s.webMode.Get() == webModeTask },
				Then: func(cx *core.Scope) core.Node {
					return ui.Button{
						TextFunc: func() string { return locales.WebParseTasks(cx) },
						Variant:  ui.ButtonPrimary,
						Busy:     s.webBusy.Get,
						OnPress:  s.parseWebPageTasks,
					}
				},
			},
		},
	}
}

func (s *AppState) buildGroupPickerDialog(cx *core.Scope) core.Node {
	return ui.Dialog{
		Open: s.groupOpen.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			s.groupOpen.Set(open)
		},
		TitleFunc:       func() string { return locales.GroupDialogTitle(cx) },
		DescriptionFunc: func() string { return locales.GroupDialogDesc(cx) },
		TestID:          "group-picker-dialog",
		Style:           core.Style{Width: core.Pt(420)},
		Children: []core.Node{
			ui.RadioGroup{
				LabelFunc: func() string { return locales.GroupDialogTitle(cx) },
				Style:     core.Style{Gap: 8},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						groups := s.groupOptions.Get()
						radios := make([]core.Node, 0, len(groups))
						for i, g := range groups {
							idx := i
							label := locales.GroupOptionLabel(cx, g.Label, fmt.Sprintf("%d", len(g.TaskIDs)))
							radios = append(radios, ui.Radio{
								Text:    label,
								Checked: func() bool { return s.groupChoice.Get() == idx },
								OnChange: func(on bool) {
									if on {
										s.groupChoice.Set(idx)
									}
								},
								TestID: fmt.Sprintf("group-radio-%d", idx),
							})
						}
						return vStack(core.Style{Gap: 6}, radios...)
					}),
				},
			},
		},
		Footer: []core.Node{
			ui.Button{
				TextFunc: func() string { return locales.AlertCancel(cx) },
				Variant:  ui.ButtonOutline,
				OnPress:  func() { s.groupOpen.Set(false) },
			},
			ui.Button{
				TextFunc: func() string { return locales.GroupConfirm(cx) },
				Variant:  ui.ButtonPrimary,
				TestID:   "group-confirm-btn",
				OnPress:  s.confirmTaskGroup,
			},
		},
	}
}

func (s *AppState) buildAboutDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return ui.Dialog{
		Open: s.aboutOpen.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			s.aboutOpen.Set(open)
		},
		TitleFunc: func() string { return locales.AppTitle(cx) },
		TestID:    "about-dialog",
		Style:     core.Style{Width: core.Pt(420)},
		Children: []core.Node{
			vStack(
				core.Style{Gap: 8},
				core.Text{
					ContentFunc: func() string { return locales.AboutVersion(cx, appVersion, updateChannel) },
					Style:       ui.TypeBody,
					StyleFunc:   func() core.Style { return core.Style{Color: colors.Muted()} },
				},
				core.Text{
					ContentFunc: func() string { return locales.AboutDesc(cx) },
					Style:       ui.TypeBody,
				},
				core.Text{
					Content:   strings.TrimPrefix(repoURL, "https://"),
					Style:     ui.TypeCaption,
					StyleFunc: func() core.Style { return core.Style{Color: colors.Accent()} },
				},
			),
		},
		Footer: []core.Node{
			ui.Button{
				TextFunc: func() string { return locales.AboutIssues(cx) },
				Variant:  ui.ButtonOutline,
				OnPress: func() {
					s.app.OpenURL(issuesURL, nil)
					s.aboutOpen.Set(false)
				},
			},
			ui.Button{
				TextFunc: func() string { return locales.AboutReleases(cx) },
				Variant:  ui.ButtonOutline,
				OnPress: func() {
					s.app.OpenURL(releasesURL, nil)
					s.aboutOpen.Set(false)
				},
			},
			ui.Button{
				TextFunc: func() string { return locales.AboutRepo(cx) },
				Variant:  ui.ButtonPrimary,
				OnPress: func() {
					s.app.OpenURL(repoURL, nil)
					s.aboutOpen.Set(false)
				},
			},
		},
	}
}
