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

// platformDialog renders a WinUI 3 ContentDialog on Windows, an MD3E 28dp Dialog on Android,
// a GNOME libadwaita AdwDialog on Linux, and an adaptive ui.Dialog on Apple.
func platformDialog(cx *core.Scope, open func() bool, onOpenChange func(bool, base.Reason), titleFunc, descFunc func() string, width core.Points, testID string, body []core.Node, footer []core.Node) core.Node {
	switch cx.Env().OS() {
	case core.OSWindows:
		return winContentDialog(cx, open, onOpenChange, titleFunc, descFunc, width, testID, body, footer)
	case core.OSAndroid:
		return md3Dialog(cx, open, onOpenChange, titleFunc, descFunc, width, testID, body, footer)
	case core.OSLinux:
		return adwDialog(cx, open, onOpenChange, titleFunc, descFunc, width, testID, body, footer)
	default:
		return ui.Dialog{
			Open:            open,
			OnOpenChange:    onOpenChange,
			TitleFunc:       titleFunc,
			DescriptionFunc: descFunc,
			TestID:          testID,
			Style:           core.Style{Width: core.Pt(width)},
			Children:        body,
			Footer:          footer,
		}
	}
}

func platformDialogButton(cx *core.Scope, textFunc func() string, primary bool, disabled, busy func() bool, testID string, onPress func()) core.Node {
	switch cx.Env().OS() {
	case core.OSWindows:
		kind := winBtnStandard
		if primary {
			kind = winBtnAccent
		}
		return winButton(cx, textFunc, nil, kind, disabled, busy, testID, onPress)
	case core.OSAndroid:
		kind := md3BtnOutlined
		if primary {
			kind = md3BtnFilled
		}
		return md3Button(cx, textFunc, nil, kind, md3PosSingle, disabled, busy, testID, onPress)
	case core.OSLinux:
		kind := adwBtnRegular
		if primary {
			kind = adwBtnSuggested
		}
		return adwButton(cx, textFunc, nil, kind, false, disabled, busy, testID, onPress)
	default:
		variant := ui.ButtonOutline
		if primary {
			variant = ui.ButtonPrimary
		}
		return ui.Button{
			TextFunc: textFunc,
			Variant:  variant,
			Disabled: disabled,
			Busy:     busy,
			TestID:   testID,
			OnPress:  onPress,
		}
	}
}

func (s *AppState) buildQRLoginDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return platformDialog(
		cx,
		s.qrOpen.Get,
		func(open bool, _ base.Reason) {
			s.qrOpen.Set(open)
			if !open {
				s.CancelQRLogin()
			}
		},
		func() string { return locales.QrDialogTitle(cx) },
		nil,
		360,
		"qr-dialog",
		[]core.Node{
			vStack(
				core.Style{AlignItems: core.AlignCenter, Gap: 12, Padding: core.Symmetric(6, 0)},
				core.View{
					Style: core.Style{
						Width:          core.Pt(268),
						Height:         core.Pt(268),
						CornerRadius:   12,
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
		[]core.Node{
			platformDialogButton(cx, func() string { return locales.AlertCancel(cx) }, false, nil, nil, "qr-cancel-btn", func() {
				s.CancelQRLogin()
				s.qrOpen.Set(false)
			}),
			platformDialogButton(cx, func() string { return locales.QrRetry(cx) }, true, func() bool { return !s.qrCanRetry.Get() }, nil, "qr-retry-btn", s.StartQRSession),
		},
	)
}

func (s *AppState) buildWebHelperDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	navIconBtn := func(icon func() *core.SVG, labelFunc func() string, disabled func() bool, onPress func()) core.Node {
		switch cx.Env().OS() {
		case core.OSWindows:
			return winIconButton(cx, icon, labelFunc, disabled, "", onPress)
		case core.OSAndroid:
			return md3IconButton(cx, icon, labelFunc, disabled, "", onPress)
		case core.OSLinux:
			return adwFlatIconButton(cx, icon, labelFunc, disabled, "", onPress)
		default:
			return ui.IconButton{Icon: icon, LabelFunc: labelFunc, Disabled: disabled, OnPress: onPress}
		}
	}

	return platformDialog(
		cx,
		s.webOpen.Get,
		func(open bool, _ base.Reason) {
			if !open {
				s.closeWebHelper()
			}
		},
		func() string {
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
		func() string {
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
		860,
		"web-helper-dialog",
		[]core.Node{
			vStack(
				core.Style{Gap: 8},
				hStack(
					core.Style{Gap: 6, AlignItems: core.AlignCenter},
					navIconBtn(lucide.ArrowLeft, func() string { return locales.WebBack(cx) }, func() bool { return !s.webCanBack.Get() }, func() { s.webRef.GoBack() }),
					navIconBtn(lucide.ArrowRight, func() string { return locales.WebForward(cx) }, func() bool { return !s.webCanFwd.Get() }, func() { s.webRef.GoForward() }),
					navIconBtn(lucide.RotateCw, func() string { return locales.WebReload(cx) }, nil, func() { s.webRef.Reload() }),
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
		[]core.Node{
			platformDialogButton(cx, func() string { return locales.AlertClose(cx) }, false, nil, nil, "", s.closeWebHelper),
			core.Show{
				When: func() bool { return s.webMode.Get() == webModeCookie },
				Then: func(cx *core.Scope) core.Node {
					return platformDialogButton(cx, func() string { return locales.WebExtractCookie(cx) }, true, nil, s.webBusy.Get, "", func() { s.extractWebCookies(false) })
				},
			},
			core.Show{
				When: func() bool { return s.webMode.Get() == webModeTask },
				Then: func(cx *core.Scope) core.Node {
					return platformDialogButton(cx, func() string { return locales.WebParseTasks(cx) }, true, nil, s.webBusy.Get, "", s.parseWebPageTasks)
				},
			},
		},
	)
}

func (s *AppState) buildGroupPickerDialog(cx *core.Scope) core.Node {
	return platformDialog(
		cx,
		s.groupOpen.Get,
		func(open bool, _ base.Reason) {
			s.groupOpen.Set(open)
		},
		func() string { return locales.GroupDialogTitle(cx) },
		func() string { return locales.GroupDialogDesc(cx) },
		420,
		"group-picker-dialog",
		[]core.Node{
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
		[]core.Node{
			platformDialogButton(cx, func() string { return locales.AlertCancel(cx) }, false, nil, nil, "", func() { s.groupOpen.Set(false) }),
			platformDialogButton(cx, func() string { return locales.GroupConfirm(cx) }, true, nil, nil, "group-confirm-btn", s.confirmTaskGroup),
		},
	)
}

func (s *AppState) buildAboutDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return platformDialog(
		cx,
		s.aboutOpen.Get,
		func(open bool, _ base.Reason) {
			s.aboutOpen.Set(open)
		},
		func() string { return locales.AppTitle(cx) },
		nil,
		420,
		"about-dialog",
		[]core.Node{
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
		[]core.Node{
			platformDialogButton(cx, func() string { return locales.AboutIssues(cx) }, false, nil, nil, "", func() {
				s.app.OpenURL(issuesURL, nil)
				s.aboutOpen.Set(false)
			}),
			platformDialogButton(cx, func() string { return locales.AboutReleases(cx) }, false, nil, nil, "", func() {
				s.app.OpenURL(releasesURL, nil)
				s.aboutOpen.Set(false)
			}),
			platformDialogButton(cx, func() string { return locales.AboutRepo(cx) }, true, nil, nil, "", func() {
				s.app.OpenURL(repoURL, nil)
				s.aboutOpen.Set(false)
			}),
		},
	)
}
