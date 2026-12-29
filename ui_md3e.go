package main

import (
	"fmt"
	"math"
	"strings"
	"time"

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

// MD3 Expressive 10-step shape scale (dp/pt, verified from shapes.json).
const (
	md3ShapeNone   core.Points = 0
	md3ShapeXS     core.Points = 4
	md3ShapeS      core.Points = 8
	md3ShapeM      core.Points = 12
	md3ShapeL      core.Points = 16
	md3ShapeLInc   core.Points = 20
	md3ShapeXL     core.Points = 28
	md3ShapeXLInc  core.Points = 32
	md3ShapeXXL    core.Points = 48
	md3ShapePill   core.Points = 24
	md3TouchTarget core.Points = 48 // Minimum 48x48dp touch target (android-ui-rules.md)
)

// MD3 Expressive spring motion tokens (verified from motion.json / ExpressiveMotionTokens.kt).
// Damping = 2 * dampingRatio * sqrt(stiffness * mass).
var (
	md3FastSpatial    = core.SpringConfig{Stiffness: 800, Damping: 33.94, Mass: 1} // dampingRatio 0.6
	md3DefaultSpatial = core.SpringConfig{Stiffness: 380, Damping: 31.19, Mass: 1} // dampingRatio 0.8
)

// MD3 Expressive typography scale (verified from typography.json).
// Emphasized variants keep identical FontSize & LineHeight and only raise FontWeight.
var (
	md3HeadlineMedium = core.Style{FontSize: 28, LineHeight: 36, FontWeight: core.FontWeightNormal}
	md3HeadlineEmph   = core.Style{FontSize: 28, LineHeight: 36, FontWeight: core.FontWeightMedium}
	md3TitleLarge     = core.Style{FontSize: 22, LineHeight: 28, FontWeight: core.FontWeightNormal}
	md3TitleLargeEmph = core.Style{FontSize: 22, LineHeight: 28, FontWeight: core.FontWeightMedium}
	md3TitleMedium    = core.Style{FontSize: 16, LineHeight: 24, FontWeight: core.FontWeightMedium}
	md3TitleMedEmph   = core.Style{FontSize: 16, LineHeight: 24, FontWeight: core.FontWeightBold}
	md3TitleSmall     = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightMedium}
	md3TitleSmallEmph = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightBold}
	md3BodyLarge      = core.Style{FontSize: 16, LineHeight: 24, FontWeight: core.FontWeightNormal}
	md3BodyMedium     = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightNormal}
	md3BodySmall      = core.Style{FontSize: 12, LineHeight: 16, FontWeight: core.FontWeightNormal}
	md3LabelLarge     = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightMedium}
	md3LabelLargeEmph = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightBold}
	md3LabelMedium    = core.Style{FontSize: 12, LineHeight: 16, FontWeight: core.FontWeightMedium}
	md3LabelMedEmph   = core.Style{FontSize: 12, LineHeight: 16, FontWeight: core.FontWeightBold}
)

// md3Scheme extends core.ColorScheme with semantic error roles for MD3 Expressive.
type md3Scheme struct {
	core.ColorScheme
	Error            core.Color
	OnError          core.Color
	ErrorContainer   core.Color
	OnErrorContainer core.Color
}

// md3Colors returns Material You DynamicColors when available on Android 12+,
// falling back to a full Material 3 light/dark tonal ColorScheme.
func md3Colors(cx *core.Scope) md3Scheme {
	dark := cx.Dark()
	if dyn, ok := cx.Env().DynamicColors(); ok {
		if dark {
			return md3Scheme{
				ColorScheme:      dyn.Dark,
				Error:            core.RGB(0xFFB4AB),
				OnError:          core.RGB(0x690005),
				ErrorContainer:   core.RGB(0x93000A),
				OnErrorContainer: core.RGB(0xFFDAD6),
			}
		}
		return md3Scheme{
			ColorScheme:      dyn.Light,
			Error:            core.RGB(0xBA1A1A),
			OnError:          core.RGB(0xFFFFFF),
			ErrorContainer:   core.RGB(0xFFDAD6),
			OnErrorContainer: core.RGB(0x410002),
		}
	}

	if dark {
		return md3Scheme{
			ColorScheme: core.ColorScheme{
				Primary:                 core.RGB(0xA8C7FA),
				OnPrimary:               core.RGB(0x062E6F),
				PrimaryContainer:        core.RGB(0x0842A0),
				OnPrimaryContainer:      core.RGB(0xD3E3FD),
				Secondary:               core.RGB(0xC2E7FF),
				OnSecondary:             core.RGB(0x003355),
				SecondaryContainer:      core.RGB(0x004A77),
				OnSecondaryContainer:    core.RGB(0xC2E7FF),
				Tertiary:                core.RGB(0xC4EED0),
				OnTertiary:              core.RGB(0x072711),
				TertiaryContainer:       core.RGB(0x0F5223),
				OnTertiaryContainer:     core.RGB(0xC4EED0),
				Surface:                 core.RGB(0x111318),
				OnSurface:               core.RGB(0xE2E2E9),
				SurfaceVariant:          core.RGB(0x44474E),
				OnSurfaceVariant:        core.RGB(0xC4C6D0),
				SurfaceDim:              core.RGB(0x111318),
				SurfaceBright:           core.RGB(0x37393E),
				SurfaceContainerLowest:  core.RGB(0x0C0E13),
				SurfaceContainerLow:     core.RGB(0x191C20),
				SurfaceContainer:        core.RGB(0x1D2024),
				SurfaceContainerHigh:    core.RGB(0x282A2F),
				SurfaceContainerHighest: core.RGB(0x33353A),
				Outline:                 core.RGB(0x8E9099),
				OutlineVariant:          core.RGB(0x44474E),
			},
			Error:            core.RGB(0xFFB4AB),
			OnError:          core.RGB(0x690005),
			ErrorContainer:   core.RGB(0x93000A),
			OnErrorContainer: core.RGB(0xFFDAD6),
		}
	}

	return md3Scheme{
		ColorScheme: core.ColorScheme{
			Primary:                 core.RGB(0x0B57D0),
			OnPrimary:               core.RGB(0xFFFFFF),
			PrimaryContainer:        core.RGB(0xD3E3FD),
			OnPrimaryContainer:      core.RGB(0x041E49),
			Secondary:               core.RGB(0x00639B),
			OnSecondary:             core.RGB(0xFFFFFF),
			SecondaryContainer:      core.RGB(0xC2E7FF),
			OnSecondaryContainer:    core.RGB(0x001D35),
			Tertiary:                core.RGB(0x146C2E),
			OnTertiary:              core.RGB(0xFFFFFF),
			TertiaryContainer:       core.RGB(0xC4EED0),
			OnTertiaryContainer:     core.RGB(0x072711),
			Surface:                 core.RGB(0xF8F9FA),
			OnSurface:               core.RGB(0x191C20),
			SurfaceVariant:          core.RGB(0xE0E2EC),
			OnSurfaceVariant:        core.RGB(0x44474E),
			SurfaceDim:              core.RGB(0xD9D9E0),
			SurfaceBright:           core.RGB(0xF8F9FA),
			SurfaceContainerLowest:  core.RGB(0xFFFFFF),
			SurfaceContainerLow:     core.RGB(0xF2F3F7),
			SurfaceContainer:        core.RGB(0xECEEF4),
			SurfaceContainerHigh:    core.RGB(0xE6E8EE),
			SurfaceContainerHighest: core.RGB(0xE0E2E9),
			Outline:                 core.RGB(0x74777F),
			OutlineVariant:          core.RGB(0xC4C6D0),
		},
		Error:            core.RGB(0xBA1A1A),
		OnError:          core.RGB(0xFFFFFF),
		ErrorContainer:   core.RGB(0xFFDAD6),
		OnErrorContainer: core.RGB(0x410002),
	}
}

type md3BtnKind uint8

const (
	md3BtnFilled md3BtnKind = iota
	md3BtnTonal
	md3BtnOutlined
	md3BtnError
)

// md3ButtonGroupPos controls connected ButtonGroup corner radii (expressive-components.md).
type md3ButtonGroupPos uint8

const (
	md3PosSingle md3ButtonGroupPos = iota
	md3PosLeading
	md3PosMiddle
	md3PosTrailing
)

func md3ButtonCorners(pos md3ButtonGroupPos, pressed bool) core.Corners {
	outer := md3ShapePill
	inner := md3ShapeXS
	if pressed {
		outer = md3ShapeM // Expressive pressed shape morph (24dp -> 12dp)
		inner = md3ShapeS
	}
	switch pos {
	case md3PosLeading:
		return core.Corners{TopLeft: outer, BottomLeft: outer, TopRight: inner, BottomRight: inner}
	case md3PosMiddle:
		return core.AllCorners(inner)
	case md3PosTrailing:
		return core.Corners{TopLeft: inner, BottomLeft: inner, TopRight: outer, BottomRight: outer}
	default:
		return core.AllCorners(outer)
	}
}

// md3Button renders an MD3 Expressive button: >=48dp touch target, pill resting shape,
// pressed corner morph + spring scale physics (respecting ReduceMotion) + haptics.
func md3Button(cx *core.Scope, textFunc func() string, icon func() *core.SVG, kind md3BtnKind, pos md3ButtonGroupPos, disabled, busy func() bool, testID string, onPress func()) core.Node {
	scale := core.NewAnimatedValue(cx, 1.0)
	pressed := core.NewSignal(cx, false)

	animatePress := func(down bool) {
		pressed.Set(down)
		target := 1.0
		if down {
			target = 0.97
		}
		if cx.Env().ReduceMotion() {
			scale.Set(target)
			return
		}
		ui.Spring(cx, scale, target, md3FastSpatial)
	}

	return base.Button{
		TestID:   testID,
		Disabled: disabled,
		Busy:     busy,
		LabelFunc: func() string {
			if textFunc != nil {
				return textFunc()
			}
			return ""
		},
		OnPressDown: func(core.PressEvent) { animatePress(true) },
		OnPressUp:   func(core.PressEvent) { animatePress(false) },
		OnPress: func(core.PressEvent) {
			mobile.PlayHaptic(cx, mobile.HapticLight)
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            8,
			MinHeight:      core.Pt(md3TouchTarget),
			Padding:        core.Symmetric(10, 20),
			Transition: core.Transition{
				Properties: core.TransitionBackground | core.TransitionBorder,
				Duration:   150 * time.Millisecond,
			},
		},
		StyleFunc: func() core.Style {
			c := md3Colors(cx)
			isDown := pressed.Get() && !cx.Env().ReduceMotion()
			st := core.Style{
				CornerRadii: md3ButtonCorners(pos, isDown),
				Animated:    &core.AnimatedStyle{Scale: scale},
				Disabled:    &core.Style{Opacity: core.Alpha(0.38)},
			}
			switch kind {
			case md3BtnFilled:
				st.Background = c.Primary
				st.Color = c.OnPrimary
			case md3BtnTonal:
				st.Background = c.SecondaryContainer
				st.Color = c.OnSecondaryContainer
			case md3BtnError:
				st.Background = c.ErrorContainer
				st.Color = c.OnErrorContainer
			default: // md3BtnOutlined
				st.Background = core.Transparent
				st.Color = c.Primary
				st.BorderWidth = 1
				st.BorderColor = c.Outline
			}
			return st
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return busy != nil && busy() },
				Then: func(cx *core.Scope) core.Node {
					return ui.Spinner{Size: 18}
				},
				Else: func(cx *core.Scope) core.Node {
					if icon == nil {
						return nil
					}
					return core.Icon{
						SVGFunc: icon,
						Style:   core.Style{Width: core.Pt(18), Height: core.Pt(18)},
					}
				},
			},
			core.Show{
				When: func() bool { return textFunc != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: textFunc,
						Style:       md3LabelLargeEmph,
					}
				},
			},
		},
	}
}

// md3IconButton renders a 48x48dp MD3 Expressive tonal icon button with pressed shape morph.
func md3IconButton(cx *core.Scope, icon func() *core.SVG, labelFunc func() string, disabled func() bool, testID string, onPress func()) core.Node {
	pressed := core.NewSignal(cx, false)
	return base.Button{
		TestID:      testID,
		Disabled:    disabled,
		LabelFunc:   labelFunc,
		OnPressDown: func(core.PressEvent) { pressed.Set(true) },
		OnPressUp:   func(core.PressEvent) { pressed.Set(false) },
		OnPress: func(core.PressEvent) {
			mobile.PlayHaptic(cx, mobile.HapticSelection)
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Width:          core.Pt(md3TouchTarget),
			Height:         core.Pt(md3TouchTarget),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		StyleFunc: func() core.Style {
			c := md3Colors(cx)
			r := md3ShapePill
			if pressed.Get() && !cx.Env().ReduceMotion() {
				r = md3ShapeM
			}
			return core.Style{
				CornerRadius: r,
				Background:   c.SurfaceContainerHigh,
				Color:        c.OnSurfaceVariant,
				Disabled:     &core.Style{Opacity: core.Alpha(0.38)},
			}
		},
		Children: []core.Node{
			core.Icon{
				SVGFunc: icon,
				Style:   core.Style{Width: core.Pt(20), Height: core.Pt(20)},
			},
		},
	}
}

// md3OutlinedTextField renders an MD3 OutlinedTextField (12dp shape, 48dp+ touch height, 2dp primary focus outline).
func md3OutlinedTextField(cx *core.Scope, value func() string, onChange func(string), placeholderFunc, labelFunc func() string, masked bool, testID string) core.Node {
	return core.View{
		Style: core.Style{
			MinHeight:      core.Pt(md3TouchTarget),
			CornerRadius:   md3ShapeM,
			BorderWidth:    1,
			Padding:        core.Symmetric(10, 14),
			JustifyContent: core.JustifyCenter,
		},
		StyleFunc: func() core.Style {
			c := md3Colors(cx)
			return core.Style{
				Background:  c.SurfaceContainerLowest,
				BorderColor: c.Outline,
				FocusWithin: &core.Style{
					BorderWidth: 2,
					BorderColor: c.Primary,
				},
			}
		},
		Children: []core.Node{
			core.Input{
				Value:           value,
				OnChange:        onChange,
				PlaceholderFunc: placeholderFunc,
				LabelFunc:       labelFunc,
				Masked:          masked,
				TestID:          testID,
				Style:           md3BodyLarge.Merge(core.Style{Width: core.Pct(100)}),
				StyleFunc: func() core.Style {
					c := md3Colors(cx)
					return core.Style{Color: c.OnSurface, PlaceholderColor: c.OnSurfaceVariant}
				},
			},
		},
	}
}

// md3SegmentedCorners returns MD3E expressive grouped list container corners (20dp outer, 4dp inner).
func md3SegmentedCorners(index, total int) core.Corners {
	if total <= 1 {
		return core.AllCorners(md3ShapeLInc)
	}
	if index == 0 {
		return core.Corners{TopLeft: md3ShapeLInc, TopRight: md3ShapeLInc, BottomRight: md3ShapeXS, BottomLeft: md3ShapeXS}
	}
	if index == total-1 {
		return core.Corners{TopLeft: md3ShapeXS, TopRight: md3ShapeXS, BottomRight: md3ShapeLInc, BottomLeft: md3ShapeLInc}
	}
	return core.AllCorners(md3ShapeXS)
}

// md3GroupItem renders one item inside an MD3 Expressive grouped card container.
func md3GroupItem(cx *core.Scope, index, total int, onPress func(), testID string, children ...core.Node) core.Node {
	corners := md3SegmentedCorners(index, total)
	baseStyle := core.Style{
		CornerRadii: corners,
		Padding:     core.Symmetric(14, 16),
		Gap:         10,
		MinHeight:   core.Pt(56),
	}
	styleFunc := func() core.Style {
		c := md3Colors(cx)
		return core.Style{
			Background: c.SurfaceContainerLow,
			Color:      c.OnSurface,
		}
	}
	if onPress != nil {
		return base.Button{
			TestID:    testID,
			OnPress:   func(core.PressEvent) { mobile.PlayHaptic(cx, mobile.HapticSelection); onPress() },
			Style:     baseStyle,
			StyleFunc: styleFunc,
			Children:  children,
		}
	}
	return core.View{
		TestID:    testID,
		Style:     baseStyle,
		StyleFunc: styleFunc,
		Children:  children,
	}
}

func md3SectionHeader(cx *core.Scope, titleFunc func() string) core.Node {
	return core.Text{
		ContentFunc: titleFunc,
		Style:       md3TitleSmallEmph.Merge(core.Style{Padding: core.Edges{Left: 8, Top: 6, Bottom: 2}}),
		StyleFunc:   func() core.Style { return core.Style{Color: md3Colors(cx).Primary} },
	}
}

// md3LinearWavyProgress renders an authentic MD3 Expressive LinearWavyProgressIndicator
// using core.Canvas. Falls back to a clean flat M3 track when ReduceMotion is enabled.
func md3LinearWavyProgress(cx *core.Scope, value func() float32, indeterminate func() bool, labelFunc func() string, testID string) core.Node {
	phase := core.NewSignal(cx, float32(0))
	cx.Effect(func() {
		indet := indeterminate != nil && indeterminate()
		if !indet || cx.Env().ReduceMotion() {
			return
		}
		var stop func() bool
		var tick func()
		tick = func() {
			stop = cx.AfterFunc(45*time.Millisecond, func() {
				p := phase.GetUntracked() + 0.35
				if p > float32(2*math.Pi) {
					p -= float32(2 * math.Pi)
				}
				phase.Set(p)
				tick()
			})
		}
		tick()
		cx.Cleanup(func() {
			if stop != nil {
				stop()
			}
		})
	})

	return core.Canvas{
		TestID:    testID,
		LabelFunc: labelFunc,
		Style:     core.Style{Width: core.Pct(100), Height: core.Pt(14)},
		Draw: func(d *core.Drawing, size core.Size) {
			w := float32(size.Width)
			h := float32(size.Height)
			if w <= 4 || h <= 2 {
				return
			}
			c := md3Colors(cx)
			cy := h / 2
			indet := indeterminate != nil && indeterminate()
			reduce := cx.Env().ReduceMotion()

			frac := float32(0)
			if indet {
				frac = 1.0
			} else if value != nil {
				frac = value() / 100.0
				if frac < 0 {
					frac = 0
				}
				if frac > 1 {
					frac = 1
				}
			}

			activeW := w * frac
			gap := float32(6)
			strokeW := float32(3.5)

			// Inactive track segment (flat rounded line in SecondaryContainer)
			if !indet && activeW+gap < w-2 {
				startX := activeW + gap
				if activeW <= 2 {
					startX = 2
				}
				d.BeginPath()
				d.SetStrokeColor(c.SecondaryContainer)
				d.SetLineWidth(strokeW)
				d.SetLineCap(core.CapRound)
				d.MoveTo(startX, cy)
				d.LineTo(w-2, cy)
				d.Stroke()
			}

			// Active segment: wavy sine stroke (MD3E signature), or flat if ReduceMotion
			if activeW > 2 {
				d.BeginPath()
				d.SetStrokeColor(c.Primary)
				d.SetLineWidth(strokeW)
				d.SetLineCap(core.CapRound)
				d.SetLineJoin(core.JoinRound)
				if reduce {
					d.MoveTo(2, cy)
					d.LineTo(activeW-2, cy)
				} else {
					amp := float32(2.6)
					wavelength := float32(22.0)
					ph := phase.Get()
					step := float32(2.0)
					for x := float32(2); x <= activeW-2; x += step {
						y := cy + amp*float32(math.Sin(float64(x/wavelength*2*math.Pi-ph)))
						if x == 2 {
							d.MoveTo(x, y)
						} else {
							d.LineTo(x, y)
						}
					}
				}
				d.Stroke()
			}
		},
	}
}

func (s *AppState) md3AccountPill(cx *core.Scope) core.Node {
	return core.View{
		TestID: "account-badge",
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          6,
			Padding:      core.Symmetric(6, 12),
			CornerRadius: md3ShapePill,
		},
		StyleFunc: func() core.Style {
			c := md3Colors(cx)
			switch s.account.Get().kind {
			case accountValid:
				return core.Style{Background: c.TertiaryContainer, Color: c.OnTertiaryContainer}
			case accountInvalid:
				return core.Style{Background: c.ErrorContainer, Color: c.OnErrorContainer}
			case accountChecking, accountError:
				return core.Style{Background: c.SecondaryContainer, Color: c.OnSecondaryContainer}
			default:
				return core.Style{Background: c.SurfaceContainerHigh, Color: c.OnSurfaceVariant}
			}
		},
		Children: []core.Node{
			core.Icon{
				SVGFunc: func() *core.SVG {
					switch s.account.Get().kind {
					case accountValid:
						return lucide.Check()
					case accountInvalid:
						return lucide.Info()
					default:
						return lucide.User()
					}
				},
				Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)},
			},
			core.Text{
				ContentFunc: func() string { return s.accountBadgeText(cx) },
				Style:       md3LabelMedEmph,
			},
		},
	}
}

func (s *AppState) md3RunStatusPill(cx *core.Scope) core.Node {
	return core.Show{
		When: func() bool { return s.running.Get() || s.stopping.Get() },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "run-status-badge",
				Style: core.Style{
					Padding:      core.Symmetric(6, 12),
					CornerRadius: md3ShapePill,
				},
				StyleFunc: func() core.Style {
					c := md3Colors(cx)
					if s.stopping.Get() {
						return core.Style{Background: c.ErrorContainer, Color: c.OnErrorContainer}
					}
					return core.Style{Background: c.PrimaryContainer, Color: c.OnPrimaryContainer}
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string {
							if s.stopping.Get() {
								return locales.StatusStopping(cx)
							}
							return locales.StatusRunning(cx)
						},
						Style: md3LabelMedEmph,
					},
				},
			}
		},
	}
}

// buildMD3Shell renders the Android Material 3 Expressive shell using native Material NavigationBar (mobile.TabBar)
// and native TopAppBar (ui.NavPage) with MD3E dynamic tonal surfaces, expressive shapes, and Material 3 Switch.
func (s *AppState) buildMD3Shell(cx *core.Scope) core.Node {
	tabs := []ui.ShellTab{
		{
			TextFunc:      func() string { return locales.TabMiner(cx) },
			Icon:          lucide.Play,
			TestID:        "tab-miner",
			SectionTestID: "section-miner",
			Content:       s.buildMD3MinerTab,
		},
		{
			TextFunc:      func() string { return locales.TabTasks(cx) },
			Icon:          lucide.Gift,
			TestID:        "tab-tasks",
			SectionTestID: "section-tasks",
			Badge: func() mobile.TabBadge {
				if s.running.Get() {
					return mobile.TabBadge{Dot: true}
				}
				return mobile.TabBadge{}
			},
			Content: s.buildMD3TasksTab,
		},
		{
			TextFunc:      func() string { return locales.TabSettings(cx) },
			Icon:          lucide.Settings,
			TestID:        "tab-settings",
			SectionTestID: "section-settings",
			Content:       s.buildMD3SettingsTab,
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
	}

	return core.View{
		TestID: "md3e-shell",
		Style:  core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		StyleFunc: func() core.Style {
			c := md3Colors(cx)
			return core.Style{Background: c.Surface, Color: c.OnSurface}
		},
		Children: []core.Node{shell},
	}
}

func (s *AppState) md3NavPage(cx *core.Scope, routeKey string, titleFunc func() string, trailing []core.Node, body func(cx *core.Scope) []core.Node) core.Node {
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
					StyleFunc: func() core.Style {
						return core.Style{Background: md3Colors(cx).Surface}
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{Gap: 14, Padding: core.Edges{Top: 12, Left: 16, Right: 16}},
							StyleFunc: func() core.Style {
								return core.Style{Padding: core.Edges{Top: 12, Left: 16, Right: 16, Bottom: ui.TabBarInset(cx) + 24}}
							},
							Children: body(cx),
						},
					},
				},
			},
		}, ui.NavHeader{
			Scroll:   &scroll,
			Trailing: trailing,
		})
	})
}

func (s *AppState) buildMD3MinerTab(cx *core.Scope) core.Node {
	aboutBtn := md3IconButton(cx, lucide.Info, func() string { return locales.About(cx) }, nil, "about-btn", func() { s.aboutOpen.Set(true) })
	return s.md3NavPage(
		cx,
		"miner",
		func() string { return locales.AppTitle(cx) },
		[]core.Node{aboutBtn},
		func(cx *core.Scope) []core.Node {
			return []core.Node{
				// Hero Expressive Status & Control Card (28dp ExtraLarge container)
				core.View{
					Style: core.Style{
						CornerRadius: md3ShapeXL,
						Padding:      core.All(18),
						Gap:          14,
					},
					StyleFunc: func() core.Style {
						c := md3Colors(cx)
						return core.Style{Background: c.SurfaceContainerHigh}
					},
					Children: []core.Node{
						hStack(
							core.Style{Gap: 8, Wrap: core.Wrap},
							s.md3AccountPill(cx),
							s.md3RunStatusPill(cx),
						),
						// Connected MD3E ButtonGroup for Start / Stop
						hStack(
							core.Style{Gap: 2},
							core.View{
								Style: core.Style{FlexGrow: 1},
								Children: []core.Node{
									md3Button(cx, func() string { return locales.StartBtn(cx) }, lucide.Play, md3BtnFilled, md3PosLeading,
										func() bool { return s.running.Get() || s.stopping.Get() }, nil, "start-btn", s.StartMiner),
								},
							},
							core.View{
								Style: core.Style{FlexGrow: 1},
								Children: []core.Node{
									md3Button(cx, func() string { return locales.StopBtn(cx) }, lucide.Square, md3BtnError, md3PosTrailing,
										func() bool { return !s.running.Get() && !s.stopping.Get() }, s.stopping.Get, "stop-btn", s.StopMiner),
								},
							},
						),
						core.Show{
							When: func() bool { return s.liveWatchText.Get() != "" },
							Then: func(cx *core.Scope) core.Node {
								return core.Text{
									ContentFunc: s.liveWatchText.Get,
									Style:       md3BodySmall,
									StyleFunc:   func() core.Style { return core.Style{Color: md3Colors(cx).OnSurfaceVariant} },
									TestID:      "live-watch-time",
								}
							},
						},
						core.Show{
							When: s.running.Get,
							Then: func(cx *core.Scope) core.Node {
								return md3LinearWavyProgress(cx, nil, func() bool { return true }, func() string { return locales.StatusRunning(cx) }, "miner-progress")
							},
						},
					},
				},

				// MD3E Expressive Segmented List Container for Account & Rooms
				md3SectionHeader(cx, func() string { return locales.SectionAccount(cx) }),
				vStack(
					core.Style{Gap: 2},
					// Item 0: Cookie
					md3GroupItem(cx, 0, 4, nil, "",
						hStack(
							core.Style{Gap: 10, AlignItems: core.AlignCenter},
							core.Icon{SVG: lucide.Key(), Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)},
								StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).Primary} }},
							core.Text{ContentFunc: func() string { return locales.CookieLabel(cx) }, Style: md3TitleMedium.Merge(core.Style{FlexGrow: 1})},
							md3IconButton(cx, func() *core.SVG {
								if s.cookieVisible.Get() {
									return lucide.EyeOff()
								}
								return lucide.Eye()
							}, func() string {
								if s.cookieVisible.Get() {
									return locales.CookieHide(cx)
								}
								return locales.CookieShow(cx)
							}, nil, "cookie-toggle-vis", func() { s.cookieVisible.Set(!s.cookieVisible.GetUntracked()) }),
						),
						core.Show{
							When: s.cookieVisible.Get,
							Then: func(cx *core.Scope) core.Node {
								return md3OutlinedTextField(cx, s.cookie.Get, s.cookie.Set,
									func() string { return locales.CookiePlaceholder(cx) },
									func() string { return locales.CookieLabel(cx) }, false, "cookie-input")
							},
							Else: func(cx *core.Scope) core.Node {
								return md3OutlinedTextField(cx, s.cookie.Get, s.cookie.Set,
									func() string { return locales.CookiePlaceholder(cx) },
									func() string { return locales.CookieLabel(cx) }, true, "cookie-input")
							},
						},
						// Connected MD3E ButtonGroup: QR Login + Auto-Fetch
						hStack(
							core.Style{Gap: 2},
							core.View{
								Style: core.Style{FlexGrow: 1},
								Children: []core.Node{
									md3Button(cx, func() string { return locales.QrLogin(cx) }, lucide.QrCode, md3BtnTonal, md3PosLeading, nil, nil, "qr-login-btn", s.OpenQRLogin),
								},
							},
							core.View{
								Style: core.Style{FlexGrow: 1},
								Children: []core.Node{
									md3Button(cx, func() string { return locales.AutoFetch(cx) }, lucide.Globe, md3BtnOutlined, md3PosTrailing, nil, nil, "cookie-auto-btn", func() { s.OpenWebHelper(webModeCookie) }),
								},
							},
						),
					),
					// Item 1: Rooms
					md3GroupItem(cx, 1, 4, nil, "",
						hStack(
							core.Style{Gap: 10, AlignItems: core.AlignCenter},
							core.Icon{SVG: lucide.Tv(), Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)},
								StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).Primary} }},
							core.Text{ContentFunc: func() string { return locales.RoomsLabel(cx) }, Style: md3TitleMedium},
						),
						md3OutlinedTextField(cx, s.roomsText.Get, s.roomsText.Set,
							func() string { return locales.RoomsPlaceholder(cx) },
							func() string { return locales.RoomsLabel(cx) }, false, "rooms-input"),
						md3Button(cx, func() string { return locales.AutoFetch(cx) }, lucide.Globe, md3BtnTonal, md3PosSingle, nil, nil, "room-auto-btn", func() { s.OpenWebHelper(webModeRoom) }),
					),
					// Item 2: Task IDs
					md3GroupItem(cx, 2, 4, nil, "",
						hStack(
							core.Style{Gap: 10, AlignItems: core.AlignCenter},
							core.Icon{SVG: lucide.Gift(), Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)},
								StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).Primary} }},
							core.Text{ContentFunc: func() string { return locales.TaskIdsLabel(cx) }, Style: md3TitleMedium},
						),
						md3OutlinedTextField(cx, s.taskIDsText.Get, s.taskIDsText.Set,
							func() string { return locales.TaskIdsPlaceholder(cx) },
							func() string { return locales.TaskIdsLabel(cx) }, false, "task-ids-input"),
						hStack(
							core.Style{Gap: 2},
							core.View{
								Style: core.Style{FlexGrow: 1},
								Children: []core.Node{
									md3Button(cx, func() string { return locales.TaskMode1(cx) }, nil, md3BtnTonal, md3PosLeading, nil, s.mode1Loading.Get, "task-mode1-btn", s.AutoFetchTaskIDsMode1),
								},
							},
							core.View{
								Style: core.Style{FlexGrow: 1},
								Children: []core.Node{
									md3Button(cx, func() string { return locales.TaskMode2(cx) }, lucide.Globe, md3BtnOutlined, md3PosTrailing, nil, nil, "task-mode2-btn", func() { s.OpenWebHelper(webModeTask) }),
								},
							},
						),
					),
					// Item 3: Notify URLs
					md3GroupItem(cx, 3, 4, nil, "",
						hStack(
							core.Style{Gap: 10, AlignItems: core.AlignCenter},
							core.Icon{SVG: lucide.Bell(), Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)},
								StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).Primary} }},
							core.Text{ContentFunc: func() string { return locales.NotifyUrlsLabel(cx) }, Style: md3TitleMedium},
						),
						md3OutlinedTextField(cx, s.notifyURLsText.Get, s.notifyURLsText.Set,
							func() string { return locales.NotifyUrlsPlaceholder(cx) },
							func() string { return locales.NotifyUrlsLabel(cx) }, false, "notify-urls-input"),
					),
				),

				// Live tasks preview
				core.Show{
					When: func() bool { return len(s.tasks.Get()) > 0 },
					Then: func(cx *core.Scope) core.Node {
						return vStack(
							core.Style{Gap: 8},
							md3SectionHeader(cx, func() string { return locales.TaskProgressTitle(cx) }),
							core.Each(
								s.tasks.Get,
								func(t bili.TaskProgress) string { return t.TaskID + ":" + t.TaskName },
								func(cx *core.Scope, item func() bili.TaskProgress, _ func() int) core.Node {
									return s.buildMD3TaskItem(cx, item)
								},
							),
						)
					},
				},
			}
		},
	)
}

func (s *AppState) buildMD3TasksTab(cx *core.Scope) core.Node {
	return s.md3NavPage(
		cx,
		"tasks",
		func() string { return locales.TaskProgressTitle(cx) },
		[]core.Node{
			md3IconButton(cx, lucide.RefreshCw, func() string { return locales.RefreshTasksBtn(cx) }, nil, "header-refresh-btn", func() { s.RefreshTasks(true) }),
		},
		func(cx *core.Scope) []core.Node {
			return []core.Node{
				md3SectionHeader(cx, func() string { return locales.SectionRewards(cx) }),
				vStack(
					core.Style{Gap: 2},
					md3GroupItem(cx, 0, 2, nil, "",
						hStack(
							core.Style{Gap: 12, AlignItems: core.AlignCenter},
							vStack(
								core.Style{FlexGrow: 1, Gap: 2},
								core.Text{ContentFunc: func() string { return locales.AutoClaimLabel(cx) }, Style: md3TitleMedium},
								core.Text{
									ContentFunc: func() string { return locales.AutoClaimHint(cx) },
									Style:       md3BodySmall,
									StyleFunc:   func() core.Style { return core.Style{Color: md3Colors(cx).OnSurfaceVariant} },
								},
							),
							// Native Android Material 3 Switch (core.SystemSwitch via ui.Switch + SystemOn)
							ui.Switch{
								Checked: s.autoClaimRewards.Get,
								OnChange: func(on bool) {
									s.autoClaimRewards.Set(on)
									mobile.PlayHaptic(s.app, mobile.HapticSelection)
								},
								LabelFunc: func() string { return locales.AutoClaimLabel(cx) },
								TestID:    "auto-claim-switch",
							},
						),
					),
					md3GroupItem(cx, 1, 2, nil, "",
						hStack(
							core.Style{Gap: 2},
							core.View{
								Style: core.Style{FlexGrow: 1},
								Children: []core.Node{
									md3Button(cx, func() string { return locales.ClaimRewardsBtn(cx) }, lucide.Gift, md3BtnFilled, md3PosLeading, nil, s.claiming.Get, "claim-rewards-btn", func() { s.ClaimRewards(false, nil, "") }),
								},
							},
							core.View{
								Style: core.Style{FlexGrow: 1},
								Children: []core.Node{
									md3Button(cx, func() string { return locales.RefreshTasksBtn(cx) }, lucide.RefreshCw, md3BtnTonal, md3PosTrailing, nil, s.tasksRefreshing.Get, "refresh-tasks-btn", func() { s.RefreshTasks(true) }),
								},
							},
						),
					),
				),
				core.Show{
					When: func() bool { return len(s.tasks.Get()) > 0 },
					Then: func(cx *core.Scope) core.Node {
						return vStack(
							core.Style{Gap: 10},
							core.Each(
								s.tasks.Get,
								func(t bili.TaskProgress) string { return t.TaskID + ":" + t.TaskName },
								func(cx *core.Scope, item func() bili.TaskProgress, _ func() int) core.Node {
									return s.buildMD3TaskItem(cx, item)
								},
							),
						)
					},
					Else: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{
								CornerRadius: md3ShapeLInc,
								Padding:      core.All(18),
								MinHeight:    core.Pt(120),
							},
							StyleFunc: func() core.Style {
								return core.Style{Background: md3Colors(cx).SurfaceContainerLow}
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										if txt := s.taskText.Get(); txt != "" {
											return txt
										}
										return locales.TasksEmptyHint(cx)
									},
									Style:     md3BodySmall.Merge(core.Style{FontFamily: "monospace"}),
									StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).OnSurfaceVariant} },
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

func (s *AppState) buildMD3SettingsTab(cx *core.Scope) core.Node {
	md3Stepper := func(val func() float64, onChange func(float64), minV, maxV, step float64, testID string) core.Node {
		return hStack(
			core.Style{Gap: 6, AlignItems: core.AlignCenter},
			md3IconButton(cx, lucide.Minus, func() string { return "-" }, nil, testID+"-dec", func() {
				v := val() - step
				if v < minV {
					v = minV
				}
				onChange(v)
			}),
			core.Text{
				TestID:      testID,
				ContentFunc: func() string { return fmt.Sprintf("%.0f", val()) },
				Style:       md3TitleMedium.Merge(core.Style{MinWidth: core.Pt(36), TextAlign: core.TextAlignCenter, FontVariant: core.FontTabularNums}),
			},
			md3IconButton(cx, lucide.Plus, func() string { return "+" }, nil, testID+"-inc", func() {
				v := val() + step
				if v > maxV {
					v = maxV
				}
				onChange(v)
			}),
		)
	}

	return s.md3NavPage(
		cx,
		"settings",
		func() string { return locales.TabSettings(cx) },
		nil,
		func(cx *core.Scope) []core.Node {
			return []core.Node{
				md3SectionHeader(cx, func() string { return locales.SectionParams(cx) }),
				vStack(
					core.Style{Gap: 2},
					md3GroupItem(cx, 0, 5, nil, "",
						hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter},
							core.Text{ContentFunc: func() string { return locales.ThreadsLabel(cx) }, Style: md3BodyLarge.Merge(core.Style{FlexGrow: 1})},
							md3Stepper(s.threads.Get, s.threads.Set, 1, float64(config.MaxThreadCount), 1, "threads-input"),
						),
					),
					md3GroupItem(cx, 1, 5, nil, "",
						hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter},
							core.Text{ContentFunc: func() string { return locales.ReconnectDelayLabel(cx) }, Style: md3BodyLarge.Merge(core.Style{FlexGrow: 1})},
							md3Stepper(s.reconnectDelay.Get, s.reconnectDelay.Set, 1, 300, 1, "reconnect-input"),
						),
					),
					md3GroupItem(cx, 2, 5, nil, "",
						hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter},
							core.Text{ContentFunc: func() string { return locales.TaskIntervalLabel(cx) }, Style: md3BodyLarge.Merge(core.Style{FlexGrow: 1})},
							md3Stepper(s.taskInterval.Get, s.taskInterval.Set, 10, 600, 1, "task-interval-input"),
						),
					),
					md3GroupItem(cx, 3, 5, nil, "",
						hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter},
							core.Text{ContentFunc: func() string { return locales.VerboseLabel(cx) }, Style: md3BodyLarge.Merge(core.Style{FlexGrow: 1})},
							ui.Switch{
								Checked: s.verbose.Get,
								OnChange: func(on bool) {
									s.verbose.Set(on)
									mobile.PlayHaptic(s.app, mobile.HapticSelection)
								},
								LabelFunc: func() string { return locales.VerboseLabel(cx) },
								TestID:    "verbose-switch",
							},
						),
					),
					md3GroupItem(cx, 4, 5, nil, "",
						hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter},
							core.Text{ContentFunc: func() string { return locales.DisableTaskNotifyLabel(cx) }, Style: md3BodyLarge.Merge(core.Style{FlexGrow: 1})},
							ui.Switch{
								Checked: s.disableTaskNotify.Get,
								OnChange: func(on bool) {
									s.disableTaskNotify.Set(on)
									mobile.PlayHaptic(s.app, mobile.HapticSelection)
								},
								LabelFunc: func() string { return locales.DisableTaskNotifyLabel(cx) },
								TestID:    "disable-notify-switch",
							},
						),
					),
				),

				md3SectionHeader(cx, func() string { return locales.SectionConfig(cx) }),
				vStack(
					core.Style{Gap: 2},
					md3GroupItem(cx, 0, 2, s.LoadConfigDialog, "load-config-btn",
						hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter},
							core.Icon{SVG: lucide.FolderOpen(), Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
							core.Text{ContentFunc: func() string { return locales.LoadConfigBtn(cx) }, Style: md3BodyLarge.Merge(core.Style{FlexGrow: 1})},
							core.Icon{SVG: lucide.ChevronRight(), Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)}},
						),
					),
					md3GroupItem(cx, 1, 2, s.SaveConfigDialog, "save-config-btn",
						hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter},
							core.Icon{SVG: lucide.Save(), Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}},
							core.Text{ContentFunc: func() string { return locales.SaveConfigBtn(cx) }, Style: md3BodyLarge.Merge(core.Style{FlexGrow: 1})},
							core.Icon{SVG: lucide.ChevronRight(), Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)}},
						),
					),
				),

				md3SectionHeader(cx, func() string { return locales.SectionLogs(cx) }),
				vStack(
					core.Style{Gap: 2},
					md3GroupItem(cx, 0, 2, s.ClearLogs, "clear-logs-btn",
						hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter},
							core.Icon{SVG: lucide.Trash(), Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)},
								StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).Error} }},
							core.Text{ContentFunc: func() string { return locales.ClearLogsBtn(cx) }, Style: md3BodyLarge.Merge(core.Style{FlexGrow: 1}),
								StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).Error} }},
						),
					),
					md3GroupItem(cx, 1, 2, nil, "",
						core.Scroll{
							Style: core.Style{FlexGrow: 1, MaxHeight: core.Pt(240)},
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
									Style:     core.Style{FontSize: 12, LineHeight: 18, FontFamily: "monospace"},
									StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).OnSurfaceVariant} },
									TestID:    "log-content",
								},
							},
						},
					),
				),
			}
		},
	)
}

func (s *AppState) buildMD3TaskItem(cx *core.Scope, get func() bili.TaskProgress) core.Node {
	return core.View{
		Style: core.Style{
			Padding:      core.All(16),
			CornerRadius: md3ShapeLInc,
			Gap:          10,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: md3Colors(cx).SurfaceContainerLow}
		},
		Children: []core.Node{
			hStack(
				core.Style{AlignItems: core.AlignCenter, Gap: 8},
				core.Text{
					ContentFunc: func() string { return get().TaskName },
					Style:       md3TitleMedEmph.Merge(core.Style{FlexGrow: 1}),
				},
				core.View{
					Style: core.Style{Padding: core.Symmetric(4, 10), CornerRadius: md3ShapePill},
					StyleFunc: func() core.Style {
						c := md3Colors(cx)
						t := get()
						if t.Status == 6 || t.IsCompleted() {
							return core.Style{Background: c.TertiaryContainer, Color: c.OnTertiaryContainer}
						}
						return core.Style{Background: c.PrimaryContainer, Color: c.OnPrimaryContainer}
					},
					Children: []core.Node{
						core.Text{
							ContentFunc: func() string {
								t := get()
								if t.Status == 6 {
									return locales.StatusClaimed(cx)
								}
								if t.IsCompleted() {
									return locales.StatusDone(cx)
								}
								return fmt.Sprintf("%d%%", miner.ProgressPercent(t.CurValue, t.LimitValue))
							},
							Style: md3LabelMedEmph,
						},
					},
				},
			),
			core.Text{
				ContentFunc: func() string {
					t := get()
					return locales.TaskCountLabel(cx, formatNum(t.CurValue), formatNum(t.LimitValue))
				},
				Style:     md3BodySmall.Merge(core.Style{FontVariant: core.FontTabularNums}),
				StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).OnSurfaceVariant} },
			},
			md3LinearWavyProgress(
				cx,
				func() float32 {
					t := get()
					return float32(miner.ProgressPercent(t.CurValue, t.LimitValue))
				},
				nil,
				func() string { return get().TaskName },
				"",
			),
			core.Show{
				When: func() bool { return len(get().CheckPoints) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return vStack(
						core.Style{Gap: 6, Padding: core.Edges{Left: 8, Top: 4}},
						core.Each(
							func() []bili.TaskCheckpointProgress { return get().CheckPoints },
							func(cp bili.TaskCheckpointProgress) string { return cp.SID },
							func(cx *core.Scope, cp func() bili.TaskCheckpointProgress, _ func() int) core.Node {
								return hStack(
									core.Style{Gap: 8, AlignItems: core.AlignCenter},
									core.Text{
										ContentFunc: func() string { return checkpointDisplayName(cp()) },
										Style:       md3BodySmall.Merge(core.Style{FlexGrow: 1}),
										StyleFunc:   func() core.Style { return core.Style{Color: md3Colors(cx).OnSurfaceVariant} },
									},
									core.Text{
										ContentFunc: func() string {
											c := cp()
											return locales.TaskCountLabel(cx, formatNum(c.CurValue), formatNum(c.LimitValue))
										},
										Style:     md3BodySmall.Merge(core.Style{FontVariant: core.FontTabularNums}),
										StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).OnSurfaceVariant} },
									},
									core.Text{
										ContentFunc: func() string {
											c := cp()
											if c.Status == 6 {
												return locales.StatusClaimed(cx)
											}
											if c.IsCompleted() {
												return locales.StatusDone(cx)
											}
											return fmt.Sprintf("%d%%", miner.ProgressPercent(c.CurValue, c.LimitValue))
										},
										Style:     md3LabelMedEmph,
										StyleFunc: func() core.Style { return core.Style{Color: md3Colors(cx).Primary} },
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

// md3Dialog renders an MD3 Expressive Dialog (28dp ExtraLarge shape, SurfaceContainerHigh, 24dp padding).
func md3Dialog(cx *core.Scope, open func() bool, onOpenChange func(bool, base.Reason), titleFunc, descFunc func() string, width core.Points, testID string, body []core.Node, footer []core.Node) core.Node {
	return base.Dialog{
		Open:         open,
		OnOpenChange: onOpenChange,
		LabelFunc:    titleFunc,
		TestID:       testID,
		BackdropStyle: core.Style{
			Background: core.RGBA(0x000000, 0.36),
		},
		PopupStyle: core.Style{
			Width:        core.Pt(width),
			MaxWidth:     core.Pct(92),
			CornerRadius: md3ShapeXL, // 28dp ExtraLarge (shapes.json)
			Padding:      core.All(24),
			Gap:          16,
		},
		PopupStyleFunc: func() core.Style {
			c := md3Colors(cx)
			return core.Style{Background: c.SurfaceContainerHigh, Color: c.OnSurface}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return titleFunc != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: titleFunc,
						Style:       md3TitleLargeEmph,
						StyleFunc:   func() core.Style { return core.Style{Color: md3Colors(cx).OnSurface} },
					}
				},
			},
			core.Show{
				When: func() bool { return descFunc != nil && descFunc() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: descFunc,
						Style:       md3BodyMedium,
						StyleFunc:   func() core.Style { return core.Style{Color: md3Colors(cx).OnSurfaceVariant} },
					}
				},
			},
			vStack(core.Style{Gap: 10}, body...),
			core.Show{
				When: func() bool { return len(footer) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return hStack(
						core.Style{JustifyContent: core.JustifyEnd, Gap: 8, Wrap: core.Wrap},
						footer...,
					)
				},
			},
		},
	}
}
