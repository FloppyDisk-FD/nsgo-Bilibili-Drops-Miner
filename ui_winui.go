package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/bili"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/config"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/miner"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/locales"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// winPalette holds Windows 11 Fluent Design 2 / WinUI 3 semantic tokens.
type winPalette struct {
	// Mica / Layer surfaces
	MicaFallback  core.Color
	LayerFill     core.Color
	LayerAltFill  core.Color
	CardFill      core.Color
	CardStroke    core.Color
	DividerStroke core.Color

	// Control surfaces & strokes
	ControlFill            core.Color
	ControlFillSecondary   core.Color
	ControlFillTertiary    core.Color
	ControlStroke          core.Color
	ControlStrokeBottom    core.Color
	ControlStrongStroke    core.Color
	SubtleFillSecondary    core.Color
	SubtleFillTertiary     core.Color
	DialogSurface          core.Color
	DialogFooterSurface    core.Color
	SmokeScrim             core.Color

	// Accent (system accent or WinUI 3 default blue)
	AccentFill          core.Color
	AccentFillSecondary core.Color
	AccentFillTertiary  core.Color
	TextOnAccent        core.Color
	AccentText          core.Color

	// Typography
	TextPrimary   core.Color
	TextSecondary core.Color
	TextTertiary  core.Color

	// Semantic status (WinUI 3 InfoBar & Badges)
	SuccessBg, SuccessFg core.Color
	CautionBg, CautionFg core.Color
	CriticalBg, CriticalFg core.Color
	InfoBg, InfoFg       core.Color
}

func winTokens(cx *core.Scope) winPalette {
	dark := cx.Dark()
	sysAccent := cx.Env().AccentColor()

	if dark {
		accent := core.RGB(0x60CDFF)
		accentHover := core.RGB(0x60CDFF).Faded(0.90)
		accentPress := core.RGB(0x60CDFF).Faded(0.80)
		textOnAccent := core.RGB(0x000000)
		if sysAccent != 0 {
			accent = sysAccent
			accentHover = sysAccent.Faded(0.90)
			accentPress = sysAccent.Faded(0.80)
			textOnAccent = core.RGB(0xFFFFFF)
		}
		return winPalette{
			MicaFallback:         core.RGB(0x202020),
			LayerFill:            core.RGBA(0x3A3A3A, 0.30),
			LayerAltFill:         core.RGBA(0xFFFFFF, 0.0538),
			CardFill:             core.RGBA(0xFFFFFF, 0.0512),
			CardStroke:           core.RGBA(0x000000, 0.18),
			DividerStroke:        core.RGBA(0xFFFFFF, 0.0837),
			ControlFill:          core.RGBA(0xFFFFFF, 0.0605),
			ControlFillSecondary: core.RGBA(0xFFFFFF, 0.0837),
			ControlFillTertiary:  core.RGBA(0xFFFFFF, 0.0326),
			ControlStroke:        core.RGBA(0xFFFFFF, 0.0698),
			ControlStrokeBottom:  core.RGBA(0xFFFFFF, 0.093),
			ControlStrongStroke:  core.RGBA(0xFFFFFF, 0.5442),
			SubtleFillSecondary:  core.RGBA(0xFFFFFF, 0.0605),
			SubtleFillTertiary:   core.RGBA(0xFFFFFF, 0.0419),
			DialogSurface:        core.RGB(0x2B2B2B),
			DialogFooterSurface:  core.RGB(0x202020),
			SmokeScrim:           core.RGBA(0x000000, 0.45),
			AccentFill:           accent,
			AccentFillSecondary:  accentHover,
			AccentFillTertiary:   accentPress,
			TextOnAccent:         textOnAccent,
			AccentText:           core.RGB(0x99EBFF),
			TextPrimary:          core.RGB(0xFFFFFF),
			TextSecondary:        core.RGBA(0xFFFFFF, 0.786),
			TextTertiary:         core.RGBA(0xFFFFFF, 0.5442),
			SuccessBg:            core.RGB(0x393D1B),
			SuccessFg:            core.RGB(0x6CCB5F),
			CautionBg:            core.RGB(0x433519),
			CautionFg:            core.RGB(0xFCE100),
			CriticalBg:           core.RGB(0x442726),
			CriticalFg:           core.RGB(0xFF99A4),
			InfoBg:               core.RGBA(0xFFFFFF, 0.0512),
			InfoFg:               core.RGB(0x60CDFF),
		}
	}

	accent := core.RGB(0x005FB8)
	accentHover := core.RGB(0x005FB8).Faded(0.90)
	accentPress := core.RGB(0x005FB8).Faded(0.80)
	if sysAccent != 0 {
		accent = sysAccent
		accentHover = sysAccent.Faded(0.90)
		accentPress = sysAccent.Faded(0.80)
	}
	return winPalette{
		MicaFallback:         core.RGB(0xF3F3F3),
		LayerFill:            core.RGBA(0xFFFFFF, 0.55),
		LayerAltFill:         core.RGB(0xFFFFFF),
		CardFill:             core.RGBA(0xFFFFFF, 0.72),
		CardStroke:           core.RGBA(0x000000, 0.0578),
		DividerStroke:        core.RGBA(0x000000, 0.0803),
		ControlFill:          core.RGBA(0xFFFFFF, 0.72),
		ControlFillSecondary: core.RGBA(0xF9F9F9, 0.55),
		ControlFillTertiary:  core.RGBA(0xF9F9F9, 0.30),
		ControlStroke:        core.RGBA(0x000000, 0.0578),
		ControlStrokeBottom:  core.RGBA(0x000000, 0.1622),
		ControlStrongStroke:  core.RGBA(0x000000, 0.4458),
		SubtleFillSecondary:  core.RGBA(0x000000, 0.0373),
		SubtleFillTertiary:   core.RGBA(0x000000, 0.0241),
		DialogSurface:        core.RGB(0xFFFFFF),
		DialogFooterSurface:  core.RGB(0xF3F3F3),
		SmokeScrim:           core.RGBA(0x000000, 0.30),
		AccentFill:           accent,
		AccentFillSecondary:  accentHover,
		AccentFillTertiary:   accentPress,
		TextOnAccent:         core.RGB(0xFFFFFF),
		AccentText:           core.RGB(0x003E92),
		TextPrimary:          core.RGBA(0x000000, 0.8956),
		TextSecondary:        core.RGBA(0x000000, 0.6063),
		TextTertiary:         core.RGBA(0x000000, 0.4458),
		SuccessBg:            core.RGB(0xDFF6DD),
		SuccessFg:            core.RGB(0x0F7B0F),
		CautionBg:            core.RGB(0xFFF4CE),
		CautionFg:            core.RGB(0x9D5D00),
		CriticalBg:           core.RGB(0xFDE7E9),
		CriticalFg:           core.RGB(0xC42B1C),
		InfoBg:               core.RGBA(0xFFFFFF, 0.72),
		InfoFg:               core.RGB(0x005FB8),
	}
}

// WinUI 3 / Fluent 2 typography styles.
var (
	winTypeTitleLarge = core.Style{FontSize: 28, LineHeight: 36, FontWeight: core.FontWeightSemibold}
	winTypeSubtitle   = core.Style{FontSize: 16, LineHeight: 22, FontWeight: core.FontWeightSemibold}
	winTypeBodyStrong = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightSemibold}
	winTypeBody       = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightNormal}
	winTypeCaption    = core.Style{FontSize: 12, LineHeight: 16, FontWeight: core.FontWeightNormal}
)

type winBtnKind uint8

const (
	winBtnStandard winBtnKind = iota
	winBtnAccent
	winBtnSubtle
	winBtnDanger
)

// winButton renders an authentic WinUI 3 Button (4pt corner radius, 32pt height, elevation bottom stroke).
func winButton(cx *core.Scope, textFunc func() string, icon func() *core.SVG, kind winBtnKind, disabled, busy func() bool, testID string, onPress func()) core.Node {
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
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            8,
			MinHeight:      core.Pt(32),
			Padding:        core.Symmetric(5, 12),
			CornerRadius:   4,
			BorderWidth:    1,
			Cursor:         core.CursorPointer,
			Transition: core.Transition{
				Properties: core.TransitionBackground | core.TransitionBorder,
				Duration:   120 * time.Millisecond,
			},
		},
		StyleFunc: func() core.Style {
			t := winTokens(cx)
			switch kind {
			case winBtnAccent:
				return core.Style{
					Background:   t.AccentFill,
					Color:        t.TextOnAccent,
					BorderColor:  t.AccentFill,
					BorderColors: core.EdgeColors{Top: t.AccentFill, Left: t.AccentFill, Right: t.AccentFill, Bottom: core.RGBA(0x000000, 0.28)},
					Hover:        &core.Style{Background: t.AccentFillSecondary, BorderColor: t.AccentFillSecondary},
					Active:       &core.Style{Background: t.AccentFillTertiary, BorderColor: t.AccentFillTertiary},
					Disabled:     &core.Style{Opacity: core.Alpha(0.45)},
				}
			case winBtnDanger:
				return core.Style{
					Background:  t.CriticalBg,
					Color:       t.CriticalFg,
					BorderColor: t.CriticalFg.Faded(0.35),
					Hover:       &core.Style{Background: t.CriticalFg.Faded(0.18)},
					Active:      &core.Style{Background: t.CriticalFg.Faded(0.26)},
					Disabled:    &core.Style{Opacity: core.Alpha(0.45)},
				}
			case winBtnSubtle:
				return core.Style{
					Background:  core.Transparent,
					Color:       t.TextPrimary,
					BorderColor: core.Transparent,
					Hover:       &core.Style{Background: t.SubtleFillSecondary},
					Active:      &core.Style{Background: t.SubtleFillTertiary},
					Disabled:    &core.Style{Opacity: core.Alpha(0.45)},
				}
			default: // winBtnStandard
				return core.Style{
					Background:   t.ControlFill,
					Color:        t.TextPrimary,
					BorderColor:  t.ControlStroke,
					BorderColors: core.EdgeColors{Top: t.ControlStroke, Left: t.ControlStroke, Right: t.ControlStroke, Bottom: t.ControlStrokeBottom},
					Hover:        &core.Style{Background: t.ControlFillSecondary},
					Active:       &core.Style{Background: t.ControlFillTertiary, BorderColors: core.AllColors(t.ControlStroke)},
					Disabled:     &core.Style{Opacity: core.Alpha(0.45)},
				}
			}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return busy != nil && busy() },
				Then: func(cx *core.Scope) core.Node {
					return ui.Spinner{Size: 14}
				},
				Else: func(cx *core.Scope) core.Node {
					if icon == nil {
						return nil
					}
					return core.Icon{
						SVGFunc: icon,
						Style:   core.Style{Width: core.Pt(15), Height: core.Pt(15)},
					}
				},
			},
			core.Show{
				When: func() bool { return textFunc != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: textFunc,
						Style:       winTypeBody,
					}
				},
			},
		},
	}
}

func winIconButton(cx *core.Scope, icon func() *core.SVG, labelFunc func() string, disabled func() bool, testID string, onPress func()) core.Node {
	return base.Button{
		TestID:    testID,
		Disabled:  disabled,
		LabelFunc: labelFunc,
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Width:          core.Pt(32),
			Height:         core.Pt(32),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			CornerRadius:   4,
			BorderWidth:    1,
			Cursor:         core.CursorPointer,
		},
		StyleFunc: func() core.Style {
			t := winTokens(cx)
			return core.Style{
				Background:   t.ControlFill,
				Color:        t.TextPrimary,
				BorderColor:  t.ControlStroke,
				BorderColors: core.EdgeColors{Top: t.ControlStroke, Left: t.ControlStroke, Right: t.ControlStroke, Bottom: t.ControlStrokeBottom},
				Hover:        &core.Style{Background: t.ControlFillSecondary},
				Active:       &core.Style{Background: t.ControlFillTertiary},
				Disabled:     &core.Style{Opacity: core.Alpha(0.4)},
			}
		},
		Children: []core.Node{
			core.Icon{
				SVGFunc: icon,
				Style:   core.Style{Width: core.Pt(15), Height: core.Pt(15)},
			},
		},
	}
}

// winTextBox renders a WinUI 3 TextBox with its signature 2px bottom accent focus bar.
func winTextBox(cx *core.Scope, value func() string, onChange func(string), placeholderFunc, labelFunc func() string, masked bool, testID string) core.Node {
	return core.View{
		Style: core.Style{
			MinHeight:      core.Pt(32),
			CornerRadius:   4,
			Borders:        core.Edges{Top: 1, Left: 1, Right: 1, Bottom: 1},
			Padding:        core.Symmetric(4, 10),
			JustifyContent: core.JustifyCenter,
		},
		StyleFunc: func() core.Style {
			t := winTokens(cx)
			return core.Style{
				Background:   t.ControlFill,
				BorderColors: core.EdgeColors{Top: t.ControlStroke, Left: t.ControlStroke, Right: t.ControlStroke, Bottom: t.ControlStrongStroke},
				Hover:        &core.Style{Background: t.ControlFillSecondary},
				FocusWithin: &core.Style{
					Background:   t.LayerAltFill,
					Borders:      core.Edges{Top: 1, Left: 1, Right: 1, Bottom: 2},
					BorderColors: core.EdgeColors{Top: t.ControlStroke, Left: t.ControlStroke, Right: t.ControlStroke, Bottom: t.AccentFill},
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
				Style:           winTypeBody.Merge(core.Style{Width: core.Pct(100)}),
				StyleFunc: func() core.Style {
					t := winTokens(cx)
					return core.Style{Color: t.TextPrimary, PlaceholderColor: t.TextSecondary}
				},
			},
		},
	}
}

// winToggleSwitch renders an authentic WinUI 3 ToggleSwitch (40x20 pill, 12x12 thumb, hairline border when off).
func winToggleSwitch(cx *core.Scope, checked func() bool, onChange func(bool), labelFunc func() string, testID string) core.Node {
	start := 0.0
	shown := core.Untracked(cx, checked)
	if shown {
		start = 1
	}
	anim := core.NewAnimatedValue(cx, start)
	knobX := core.Interpolate(anim, core.Interpolation{Input: []float64{0, 1}, Output: []float64{0, 20}})
	valMemo := core.NewMemo(cx, checked)
	cx.Effect(func() {
		next := valMemo.Get()
		if next == shown {
			return
		}
		shown = next
		to := 0.0
		if next {
			to = 1
		}
		if cx.Env().ReduceMotion() {
			anim.Set(to)
		} else {
			ui.Spring(cx, anim, to, core.SpringConfig{Stiffness: 500, Damping: 36, Mass: 1})
		}
	})

	return base.Switch{
		Checked:   checked,
		OnChange:  onChange,
		LabelFunc: labelFunc,
		TestID:    testID,
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        10,
			Cursor:     core.CursorPointer,
		},
		TrackStyle: core.Style{
			Width:          core.Pt(40),
			Height:         core.Pt(20),
			CornerRadius:   10,
			Padding:        core.All(3),
			JustifyContent: core.JustifyCenter,
			BorderWidth:    1,
		},
		TrackStyleFunc: func() core.Style {
			t := winTokens(cx)
			if checked() {
				return core.Style{
					Background:  t.AccentFill,
					BorderColor: t.AccentFill,
					Hover:       &core.Style{Background: t.AccentFillSecondary},
				}
			}
			return core.Style{
				Background:  core.Transparent,
				BorderColor: t.ControlStrongStroke,
				Hover:       &core.Style{Background: t.SubtleFillSecondary},
			}
		},
		ThumbStyle: core.Style{
			Width:        core.Pt(12),
			Height:       core.Pt(12),
			CornerRadius: 6,
		},
		ThumbStyleFunc: func() core.Style {
			t := winTokens(cx)
			bg := t.TextSecondary
			if checked() {
				bg = t.TextOnAccent
			}
			return core.Style{
				Background: bg,
				Animated:   &core.AnimatedStyle{TranslateX: knobX},
			}
		},
	}
}

// winNumberBox renders a WinUI 3 NumberBox with inline spin buttons.
func winNumberBox(cx *core.Scope, val func() float64, onChange func(float64), minV, maxV, step float64, labelFunc func() string, testID string) core.Node {
	dec := func() {
		v := val() - step
		if v < minV {
			v = minV
		}
		onChange(v)
	}
	inc := func() {
		v := val() + step
		if v > maxV {
			v = maxV
		}
		onChange(v)
	}
	return core.View{
		TestID: testID,
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Height:       core.Pt(32),
			CornerRadius: 4,
			BorderWidth:  1,
			Padding:      core.Symmetric(0, 4),
			Gap:          4,
		},
		StyleFunc: func() core.Style {
			t := winTokens(cx)
			return core.Style{
				Background:   t.ControlFill,
				BorderColor:  t.ControlStroke,
				BorderColors: core.EdgeColors{Top: t.ControlStroke, Left: t.ControlStroke, Right: t.ControlStroke, Bottom: t.ControlStrokeBottom},
			}
		},
		Children: []core.Node{
			base.Button{
				Label:   "-",
				OnPress: func(core.PressEvent) { dec() },
				Style:   core.Style{Width: core.Pt(24), Height: core.Pt(24), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadius: 3, Cursor: core.CursorPointer},
				StyleFunc: func() core.Style {
					t := winTokens(cx)
					return core.Style{Color: t.TextPrimary, Hover: &core.Style{Background: t.SubtleFillSecondary}}
				},
				Children: []core.Node{core.Text{Content: "−", Style: winTypeBody}},
			},
			core.Text{
				ContentFunc: func() string { return fmt.Sprintf("%.0f", val()) },
				Style:       winTypeBody.Merge(core.Style{MinWidth: core.Pt(42), TextAlign: core.TextAlignCenter, FontVariant: core.FontTabularNums}),
				StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextPrimary} },
			},
			base.Button{
				Label:   "+",
				OnPress: func(core.PressEvent) { inc() },
				Style:   core.Style{Width: core.Pt(24), Height: core.Pt(24), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadius: 3, Cursor: core.CursorPointer},
				StyleFunc: func() core.Style {
					t := winTokens(cx)
					return core.Style{Color: t.TextPrimary, Hover: &core.Style{Background: t.SubtleFillSecondary}}
				},
				Children: []core.Node{core.Text{Content: "+", Style: winTypeBody}},
			},
		},
	}
}

// winSettingsCard renders a WinUI 3 SettingsCard (8pt corner radius, hairline border, icon + header + action/below).
func winSettingsCard(cx *core.Scope, icon func() *core.SVG, titleFunc, descFunc func() string, trailing core.Node, below core.Node, onPress func(), testID string) core.Node {
	headerChildren := make([]core.Node, 0, 3)
	if icon != nil {
		headerChildren = append(headerChildren, core.Icon{
			SVGFunc: icon,
			Style:   core.Style{Width: core.Pt(18), Height: core.Pt(18)},
			StyleFunc: func() core.Style {
				return core.Style{Color: winTokens(cx).TextPrimary}
			},
		})
	}
	textCol := vStack(
		core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2},
		core.Text{
			ContentFunc: titleFunc,
			Style:       winTypeBody,
			StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextPrimary} },
		},
	)
	if descFunc != nil {
		textCol = vStack(
			core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2},
			core.Text{
				ContentFunc: titleFunc,
				Style:       winTypeBody,
				StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextPrimary} },
			},
			core.Text{
				ContentFunc: descFunc,
				Style:       winTypeCaption,
				StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextSecondary} },
			},
		)
	}
	headerChildren = append(headerChildren, textCol)
	if trailing != nil {
		headerChildren = append(headerChildren, trailing)
	}

	children := []core.Node{
		hStack(core.Style{Gap: 14, AlignItems: core.AlignCenter}, headerChildren...),
	}
	if below != nil {
		children = append(children, below)
	}

	cardStyle := core.Style{
		CornerRadius: 6,
		BorderWidth:  1,
		Padding:      core.Symmetric(14, 16),
		Gap:          10,
	}
	cardStyleFunc := func() core.Style {
		t := winTokens(cx)
		st := core.Style{
			Background:  t.CardFill,
			BorderColor: t.CardStroke,
		}
		if onPress != nil {
			st.Hover = &core.Style{Background: t.ControlFillSecondary}
			st.Active = &core.Style{Background: t.ControlFillTertiary}
			st.Cursor = core.CursorPointer
		}
		return st
	}

	if onPress != nil {
		return base.Button{
			TestID:    testID,
			LabelFunc: titleFunc,
			OnPress:   func(core.PressEvent) { onPress() },
			Style:     cardStyle,
			StyleFunc: cardStyleFunc,
			Children:  children,
		}
	}
	return core.View{
		TestID:    testID,
		Style:     cardStyle,
		StyleFunc: cardStyleFunc,
		Children:  children,
	}
}

// winProgressBar renders a WinUI 3 3pt linear progress bar.
func winProgressBar(cx *core.Scope, value func() float32, indeterminate func() bool, labelFunc func() string, testID string) core.Node {
	return base.Progress{
		Value:         value,
		Indeterminate: indeterminate,
		LabelFunc:     labelFunc,
		TestID:        testID,
		Style:         core.Style{Width: core.Pct(100), Height: core.Pt(4), JustifyContent: core.JustifyCenter},
		TrackStyle:    core.Style{Width: core.Pct(100), Height: core.Pt(3), CornerRadius: 1.5, Overflow: core.Hidden},
		TrackStyleFunc: func() core.Style {
			return core.Style{Background: winTokens(cx).ControlStrongStroke.Faded(0.25)}
		},
		IndicatorStyle: core.Style{Height: core.Pt(3), CornerRadius: 1.5},
		IndicatorStyleFunc: func() core.Style {
			s := core.Style{Background: winTokens(cx).AccentFill}
			if indeterminate != nil && indeterminate() {
				s.Width = core.Pct(38)
			}
			return s
		},
	}
}

func (s *AppState) winAccountBadge(cx *core.Scope) core.Node {
	return core.View{
		TestID: "account-badge",
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          6,
			Padding:      core.Symmetric(4, 10),
			CornerRadius: 4,
			BorderWidth:  1,
		},
		StyleFunc: func() core.Style {
			t := winTokens(cx)
			switch s.account.Get().kind {
			case accountValid:
				return core.Style{Background: t.SuccessBg, Color: t.SuccessFg, BorderColor: t.SuccessFg.Faded(0.25)}
			case accountInvalid:
				return core.Style{Background: t.CriticalBg, Color: t.CriticalFg, BorderColor: t.CriticalFg.Faded(0.25)}
			case accountChecking, accountError:
				return core.Style{Background: t.CautionBg, Color: t.CautionFg, BorderColor: t.CautionFg.Faded(0.25)}
			default:
				return core.Style{Background: t.ControlFill, Color: t.TextSecondary, BorderColor: t.ControlStroke}
			}
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return s.accountBadgeText(cx) },
				Style:       winTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold}),
			},
		},
	}
}

func (s *AppState) winRunStatusBadge(cx *core.Scope) core.Node {
	return core.Show{
		When: func() bool { return s.running.Get() || s.stopping.Get() },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "run-status-badge",
				Style: core.Style{
					Padding:      core.Symmetric(4, 10),
					CornerRadius: 4,
					BorderWidth:  1,
				},
				StyleFunc: func() core.Style {
					t := winTokens(cx)
					if s.stopping.Get() {
						return core.Style{Background: t.CautionBg, Color: t.CautionFg, BorderColor: t.CautionFg.Faded(0.3)}
					}
					return core.Style{Background: t.AccentFill, Color: t.TextOnAccent, BorderColor: t.AccentFill}
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string {
							if s.stopping.Get() {
								return locales.StatusStopping(cx)
							}
							return locales.StatusRunning(cx)
						},
						Style: winTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold}),
					},
				},
			}
		},
	}
}

// buildWinUIShell renders the authentic Windows 11 WinUI 3 NavigationView shell.
func (s *AppState) buildWinUIShell(cx *core.Scope) core.Node {
	navItem := func(idx int, labelFunc func() string, icon func() *core.SVG, testID string, showDot func() bool) core.Node {
		selected := func() bool { return s.activeTab.Get() == idx }
		return base.Button{
			TestID:    testID,
			Selected:  selected,
			LabelFunc: labelFunc,
			OnPress:   func(core.PressEvent) { s.SelectTab(idx) },
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Height:       core.Pt(36),
				CornerRadius: 4,
				Padding:      core.Edges{Left: 0, Right: 12},
				Gap:          10,
				Cursor:       core.CursorPointer,
				Transition: core.Transition{
					Properties: core.TransitionBackground,
					Duration:   120 * time.Millisecond,
				},
			},
			StyleFunc: func() core.Style {
				t := winTokens(cx)
				bg := core.Transparent
				if selected() {
					bg = t.SubtleFillSecondary
				}
				return core.Style{
					Background: bg,
					Color:      t.TextPrimary,
					Hover:      &core.Style{Background: t.SubtleFillSecondary},
					Active:     &core.Style{Background: t.SubtleFillTertiary},
				}
			},
			Children: []core.Node{
				// Signature WinUI 3 3x16pt vertical accent pill selection indicator
				core.View{
					TestID: testID + "-indicator",
					Style: core.Style{
						Width:        core.Pt(3),
						Height:       core.Pt(16),
						CornerRadius: 1.5,
					},
					StyleFunc: func() core.Style {
						if selected() {
							return core.Style{Background: winTokens(cx).AccentFill}
						}
						return core.Style{Background: core.Transparent}
					},
				},
				core.Icon{
					SVGFunc: icon,
					Style:   core.Style{Width: core.Pt(16), Height: core.Pt(16)},
					StyleFunc: func() core.Style {
						if selected() {
							return core.Style{Color: winTokens(cx).AccentFill}
						}
						return core.Style{Color: winTokens(cx).TextSecondary}
					},
				},
				core.Text{
					ContentFunc: labelFunc,
					Style:       winTypeBody.Merge(core.Style{FlexGrow: 1}),
					StyleFunc: func() core.Style {
						if selected() {
							return core.Style{FontWeight: core.FontWeightSemibold, Color: winTokens(cx).TextPrimary}
						}
						return core.Style{Color: winTokens(cx).TextPrimary}
					},
				},
				core.Show{
					When: func() bool { return showDot != nil && showDot() },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{Width: core.Pt(7), Height: core.Pt(7), CornerRadius: 3.5},
							StyleFunc: func() core.Style {
								return core.Style{Background: winTokens(cx).AccentFill}
							},
						}
					},
				},
			},
		}
	}

	pane := core.View{
		TestID: "winui-nav-pane",
		Style: core.Style{
			Width:   core.Pt(236),
			Height:  core.Pct(100),
			Padding: core.Edges{Top: 12, Bottom: 12, Left: 8, Right: 8},
			Gap:     4,
		},
		Children: []core.Node{
			// App Title Header inside NavigationView Pane
			hStack(
				core.Style{Gap: 10, Padding: core.Edges{Top: 4, Bottom: 12, Left: 10, Right: 8}},
				core.Icon{
					SVG:   lucide.Tv(),
					Style: core.Style{Width: core.Pt(18), Height: core.Pt(18)},
					StyleFunc: func() core.Style {
						return core.Style{Color: winTokens(cx).AccentFill}
					},
				},
				core.Text{
					ContentFunc: func() string { return locales.AppTitle(cx) },
					Style:       winTypeBodyStrong,
					StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextPrimary} },
				},
			),
			navItem(0, func() string { return locales.TabMiner(cx) }, lucide.Play, "tab-miner", nil),
			navItem(1, func() string { return locales.TabTasks(cx) }, lucide.Gift, "tab-tasks", s.running.Get),
			spacer(),
			// Status footer + Settings & About pinned at bottom (WinUI 3 convention)
			vStack(
				core.Style{Gap: 6, Padding: core.Symmetric(8, 8)},
				s.winAccountBadge(cx),
				s.winRunStatusBadge(cx),
			),
			core.View{
				Style:     core.Style{Height: core.Pt(1), Margin: core.Symmetric(4, 6)},
				StyleFunc: func() core.Style { return core.Style{Background: winTokens(cx).DividerStroke} },
			},
			navItem(2, func() string { return locales.TabSettings(cx) }, lucide.Settings, "tab-settings", nil),
			winButton(cx, func() string { return locales.About(cx) }, lucide.Info, winBtnSubtle, nil, nil, "about-btn", func() { s.aboutOpen.Set(true) }),
		},
	}

	contentLayer := core.View{
		TestID: "winui-content-layer",
		Style: core.Style{
			FlexGrow:    1,
			FlexShrink:  core.Shrink(1),
			Height:      core.Pct(100),
			CornerRadii: core.Corners{TopLeft: 8},
			Borders:     core.Edges{Top: 1, Left: 1},
			Overflow:    core.Hidden,
		},
		StyleFunc: func() core.Style {
			t := winTokens(cx)
			return core.Style{
				Background:  t.LayerFill,
				BorderColor: t.CardStroke,
			}
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				switch s.activeTab.Get() {
				case 1:
					return s.buildWinTasksPage(cx)
				case 2:
					return s.buildWinSettingsPage(cx)
				default:
					return s.buildWinMinerPage(cx)
				}
			}),
		},
	}

	return core.View{
		TestID: "winui-shell",
		Style:  core.Style{Width: core.Pct(100), Height: core.Pct(100), Direction: core.Row},
		StyleFunc: func() core.Style {
			t := winTokens(cx)
			// Leave transparent when Mica is active so Windows 11 Mica backdrop shines through!
			bg := t.MicaFallback
			if cx.Env().WindowMaterial() == core.WindowMaterialMica || cx.Env().WindowMaterial() == core.WindowMaterialTabbed {
				bg = core.Transparent
			}
			return core.Style{Background: bg, Color: t.TextPrimary}
		},
		Children: []core.Node{
			pane,
			contentLayer,
		},
	}
}

func (s *AppState) winPageScroll(cx *core.Scope, titleFunc func() string, headerActions []core.Node, children ...core.Node) core.Node {
	headerRow := []core.Node{
		core.Text{
			ContentFunc: titleFunc,
			Style:       winTypeTitleLarge.Merge(core.Style{FlexGrow: 1}),
			StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextPrimary} },
		},
	}
	headerRow = append(headerRow, headerActions...)

	body := make([]core.Node, 0, len(children)+1)
	body = append(body, hStack(core.Style{Gap: 8, AlignItems: core.AlignCenter, Margin: core.Edges{Bottom: 4}}, headerRow...))
	body = append(body, children...)

	return core.Scroll{
		Style: core.Style{FlexGrow: 1, Height: core.Pct(100)},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Padding: core.Edges{Top: 28, Bottom: 28, Left: 32, Right: 32},
					Gap:     12,
				},
				Children: body,
			},
		},
	}
}

func winSectionLabel(cx *core.Scope, textFunc func() string) core.Node {
	return core.Text{
		ContentFunc: textFunc,
		Style:       winTypeBodyStrong.Merge(core.Style{Margin: core.Edges{Top: 8, Bottom: 2}}),
		StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextPrimary} },
	}
}

func (s *AppState) buildWinMinerPage(cx *core.Scope) core.Node {
	return s.winPageScroll(
		cx,
		func() string { return locales.TabMiner(cx) },
		[]core.Node{
			winButton(cx, func() string { return locales.StartBtn(cx) }, lucide.Play, winBtnAccent,
				func() bool { return s.running.Get() || s.stopping.Get() }, nil, "start-btn", s.StartMiner),
			winButton(cx, func() string { return locales.StopBtn(cx) }, lucide.Square, winBtnDanger,
				func() bool { return !s.running.Get() && !s.stopping.Get() }, s.stopping.Get, "stop-btn", s.StopMiner),
		},
		// WinUI 3 InfoBar for running progress & live watch time
		core.Show{
			When: func() bool { return s.running.Get() || s.liveWatchText.Get() != "" },
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{
						CornerRadius: 6,
						BorderWidth:  1,
						Padding:      core.Symmetric(12, 16),
						Gap:          8,
					},
					StyleFunc: func() core.Style {
						t := winTokens(cx)
						return core.Style{Background: t.InfoBg, BorderColor: t.CardStroke}
					},
					Children: []core.Node{
						hStack(
							core.Style{Gap: 10, AlignItems: core.AlignCenter},
							s.winRunStatusBadge(cx),
							core.Show{
								When: func() bool { return s.liveWatchText.Get() != "" },
								Then: func(cx *core.Scope) core.Node {
									return core.Text{
										ContentFunc: s.liveWatchText.Get,
										Style:       winTypeCaption,
										StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextSecondary} },
										TestID:      "live-watch-time",
									}
								},
							},
						),
						core.Show{
							When: s.running.Get,
							Then: func(cx *core.Scope) core.Node {
								return winProgressBar(cx, nil, func() bool { return true }, func() string { return locales.StatusRunning(cx) }, "miner-progress")
							},
						},
					},
				}
			},
		},
		winSectionLabel(cx, func() string { return locales.SectionAccount(cx) }),
		// Cookie SettingsCard
		winSettingsCard(
			cx,
			lucide.Key,
			func() string { return locales.CookieLabel(cx) },
			func() string { return s.accountBadgeText(cx) },
			hStack(
				core.Style{Gap: 6},
				winIconButton(cx, func() *core.SVG {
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
				winButton(cx, func() string { return locales.QrLogin(cx) }, lucide.QrCode, winBtnAccent, nil, nil, "qr-login-btn", s.OpenQRLogin),
				winButton(cx, func() string { return locales.AutoFetch(cx) }, lucide.Globe, winBtnStandard, nil, nil, "cookie-auto-btn", func() { s.OpenWebHelper(webModeCookie) }),
			),
			core.Show{
				When: s.cookieVisible.Get,
				Then: func(cx *core.Scope) core.Node {
					return winTextBox(cx, s.cookie.Get, s.cookie.Set,
						func() string { return locales.CookiePlaceholder(cx) },
						func() string { return locales.CookieLabel(cx) }, false, "cookie-input")
				},
				Else: func(cx *core.Scope) core.Node {
					return winTextBox(cx, s.cookie.Get, s.cookie.Set,
						func() string { return locales.CookiePlaceholder(cx) },
						func() string { return locales.CookieLabel(cx) }, true, "cookie-input")
				},
			},
			nil, "",
		),
		// Rooms SettingsCard
		winSettingsCard(
			cx,
			lucide.Tv,
			func() string { return locales.RoomsLabel(cx) },
			nil,
			winButton(cx, func() string { return locales.AutoFetch(cx) }, lucide.Globe, winBtnStandard, nil, nil, "room-auto-btn", func() { s.OpenWebHelper(webModeRoom) }),
			winTextBox(cx, s.roomsText.Get, s.roomsText.Set,
				func() string { return locales.RoomsPlaceholder(cx) },
				func() string { return locales.RoomsLabel(cx) }, false, "rooms-input"),
			nil, "",
		),
		// Task IDs SettingsCard
		winSettingsCard(
			cx,
			lucide.Gift,
			func() string { return locales.TaskIdsLabel(cx) },
			nil,
			hStack(
				core.Style{Gap: 6},
				winButton(cx, func() string { return locales.TaskMode1(cx) }, nil, winBtnAccent, nil, s.mode1Loading.Get, "task-mode1-btn", s.AutoFetchTaskIDsMode1),
				winButton(cx, func() string { return locales.TaskMode2(cx) }, lucide.Globe, winBtnStandard, nil, nil, "task-mode2-btn", func() { s.OpenWebHelper(webModeTask) }),
			),
			winTextBox(cx, s.taskIDsText.Get, s.taskIDsText.Set,
				func() string { return locales.TaskIdsPlaceholder(cx) },
				func() string { return locales.TaskIdsLabel(cx) }, false, "task-ids-input"),
			nil, "",
		),
		// Notify URLs SettingsCard
		winSettingsCard(
			cx,
			lucide.Bell,
			func() string { return locales.NotifyUrlsLabel(cx) },
			nil,
			nil,
			winTextBox(cx, s.notifyURLsText.Get, s.notifyURLsText.Set,
				func() string { return locales.NotifyUrlsPlaceholder(cx) },
				func() string { return locales.NotifyUrlsLabel(cx) }, false, "notify-urls-input"),
			nil, "",
		),
		// Live task preview on Miner page
		core.Show{
			When: func() bool { return len(s.tasks.Get()) > 0 },
			Then: func(cx *core.Scope) core.Node {
				return vStack(
					core.Style{Gap: 8},
					winSectionLabel(cx, func() string { return locales.TaskProgressTitle(cx) }),
					core.Each(
						s.tasks.Get,
						func(t bili.TaskProgress) string { return t.TaskID + ":" + t.TaskName },
						func(cx *core.Scope, item func() bili.TaskProgress, _ func() int) core.Node {
							return s.buildWinTaskItem(cx, item)
						},
					),
				)
			},
		},
	)
}

func (s *AppState) buildWinTasksPage(cx *core.Scope) core.Node {
	return s.winPageScroll(
		cx,
		func() string { return locales.TaskProgressTitle(cx) },
		[]core.Node{
			winButton(cx, func() string { return locales.ClaimRewardsBtn(cx) }, lucide.Gift, winBtnAccent, nil, s.claiming.Get, "claim-rewards-btn", func() { s.ClaimRewards(false, nil, "") }),
			winButton(cx, func() string { return locales.RefreshTasksBtn(cx) }, lucide.RefreshCw, winBtnStandard, nil, s.tasksRefreshing.Get, "refresh-tasks-btn", func() { s.RefreshTasks(true) }),
		},
		winSettingsCard(
			cx,
			lucide.Gift,
			func() string { return locales.AutoClaimLabel(cx) },
			func() string { return locales.AutoClaimHint(cx) },
			winToggleSwitch(cx, s.autoClaimRewards.Get, s.autoClaimRewards.Set, func() string { return locales.AutoClaimLabel(cx) }, "auto-claim-switch"),
			nil, nil, "",
		),
		core.Show{
			When: func() bool { return len(s.tasks.Get()) > 0 },
			Then: func(cx *core.Scope) core.Node {
				return vStack(
					core.Style{Gap: 8},
					core.Each(
						s.tasks.Get,
						func(t bili.TaskProgress) string { return t.TaskID + ":" + t.TaskName },
						func(cx *core.Scope, item func() bili.TaskProgress, _ func() int) core.Node {
							return s.buildWinTaskItem(cx, item)
						},
					),
				)
			},
			Else: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{
						CornerRadius: 6,
						BorderWidth:  1,
						Padding:      core.All(16),
						MinHeight:    core.Pt(120),
					},
					StyleFunc: func() core.Style {
						t := winTokens(cx)
						return core.Style{Background: t.CardFill, BorderColor: t.CardStroke}
					},
					Children: []core.Node{
						core.Text{
							ContentFunc: func() string {
								if txt := s.taskText.Get(); txt != "" {
									return txt
								}
								return locales.TasksEmptyHint(cx)
							},
							Style:     core.Style{FontSize: 12, LineHeight: 18, FontFamily: "monospace"},
							StyleFunc: func() core.Style { return core.Style{Color: winTokens(cx).TextSecondary} },
							TestID:    "task-progress-text",
						},
					},
				}
			},
		},
	)
}

func (s *AppState) buildWinSettingsPage(cx *core.Scope) core.Node {
	return s.winPageScroll(
		cx,
		func() string { return locales.TabSettings(cx) },
		nil,
		winSectionLabel(cx, func() string { return locales.SectionParams(cx) }),
		winSettingsCard(cx, lucide.SlidersHorizontal, func() string { return locales.ThreadsLabel(cx) }, nil,
			winNumberBox(cx, s.threads.Get, s.threads.Set, 1, float64(config.MaxThreadCount), 1, func() string { return locales.ThreadsLabel(cx) }, "threads-input"),
			nil, nil, ""),
		winSettingsCard(cx, lucide.RotateCw, func() string { return locales.ReconnectDelayLabel(cx) }, nil,
			winNumberBox(cx, s.reconnectDelay.Get, s.reconnectDelay.Set, 1, 300, 1, func() string { return locales.ReconnectDelayLabel(cx) }, "reconnect-input"),
			nil, nil, ""),
		winSettingsCard(cx, lucide.Clock, func() string { return locales.TaskIntervalLabel(cx) }, nil,
			winNumberBox(cx, s.taskInterval.Get, s.taskInterval.Set, 10, 600, 1, func() string { return locales.TaskIntervalLabel(cx) }, "task-interval-input"),
			nil, nil, ""),
		winSettingsCard(cx, lucide.Terminal, func() string { return locales.VerboseLabel(cx) }, nil,
			winToggleSwitch(cx, s.verbose.Get, s.verbose.Set, func() string { return locales.VerboseLabel(cx) }, "verbose-switch"),
			nil, nil, ""),
		winSettingsCard(cx, lucide.Bell, func() string { return locales.DisableTaskNotifyLabel(cx) }, nil,
			winToggleSwitch(cx, s.disableTaskNotify.Get, s.disableTaskNotify.Set, func() string { return locales.DisableTaskNotifyLabel(cx) }, "disable-notify-switch"),
			nil, nil, ""),
		winSectionLabel(cx, func() string { return locales.SectionConfig(cx) }),
		winSettingsCard(cx, lucide.FolderOpen, func() string { return locales.LoadConfigBtn(cx) }, nil,
			core.Icon{SVG: lucide.ChevronRight(), Style: core.Style{Width: core.Pt(16), Height: core.Pt(16)}},
			nil, s.LoadConfigDialog, "load-config-btn"),
		winSettingsCard(cx, lucide.Save, func() string { return locales.SaveConfigBtn(cx) }, nil,
			core.Icon{SVG: lucide.ChevronRight(), Style: core.Style{Width: core.Pt(16), Height: core.Pt(16)}},
			nil, s.SaveConfigDialog, "save-config-btn"),
		winSectionLabel(cx, func() string { return locales.SectionLogs(cx) }),
		winSettingsCard(
			cx,
			lucide.Terminal,
			func() string { return locales.SectionLogs(cx) },
			nil,
			winButton(cx, func() string { return locales.ClearLogsBtn(cx) }, lucide.Trash, winBtnDanger, nil, nil, "clear-logs-btn", s.ClearLogs),
			core.View{
				Style: core.Style{
					CornerRadius: 4,
					BorderWidth:  1,
					Padding:      core.All(10),
					MaxHeight:    core.Pt(240),
					Overflow:     core.Hidden,
				},
				StyleFunc: func() core.Style {
					t := winTokens(cx)
					return core.Style{Background: t.LayerAltFill, BorderColor: t.CardStroke}
				},
				Children: []core.Node{
					core.Scroll{
						Style: core.Style{FlexGrow: 1, MaxHeight: core.Pt(220)},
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
								Style:     core.Style{FontSize: 12, LineHeight: 17, FontFamily: "monospace"},
								StyleFunc: func() core.Style { return core.Style{Color: winTokens(cx).TextSecondary} },
								TestID:    "log-content",
							},
						},
					},
				},
			},
			nil, "",
		),
	)
}

func (s *AppState) buildWinTaskItem(cx *core.Scope, get func() bili.TaskProgress) core.Node {
	return core.View{
		Style: core.Style{
			Padding:      core.Symmetric(12, 16),
			CornerRadius: 6,
			Gap:          8,
			BorderWidth:  1,
		},
		StyleFunc: func() core.Style {
			t := winTokens(cx)
			return core.Style{Background: t.CardFill, BorderColor: t.CardStroke}
		},
		Children: []core.Node{
			hStack(
				core.Style{AlignItems: core.AlignCenter, Gap: 10},
				core.Text{
					ContentFunc: func() string { return get().TaskName },
					Style:       winTypeBodyStrong.Merge(core.Style{FlexGrow: 1}),
					StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextPrimary} },
				},
				core.Text{
					ContentFunc: func() string {
						t := get()
						return locales.TaskCountLabel(cx, formatNum(t.CurValue), formatNum(t.LimitValue))
					},
					Style:     winTypeCaption.Merge(core.Style{FontVariant: core.FontTabularNums}),
					StyleFunc: func() core.Style { return core.Style{Color: winTokens(cx).TextSecondary} },
				},
				core.View{
					Style: core.Style{Padding: core.Symmetric(2, 8), CornerRadius: 4},
					StyleFunc: func() core.Style {
						tk := winTokens(cx)
						t := get()
						if t.Status == 6 || t.IsCompleted() {
							return core.Style{Background: tk.SuccessBg, Color: tk.SuccessFg}
						}
						return core.Style{Background: tk.AccentFill.Faded(0.14), Color: tk.AccentText}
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
							Style: winTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold}),
						},
					},
				},
			),
			winProgressBar(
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
						core.Style{Gap: 4, Padding: core.Edges{Left: 10, Top: 2}},
						core.Each(
							func() []bili.TaskCheckpointProgress { return get().CheckPoints },
							func(cp bili.TaskCheckpointProgress) string { return cp.SID },
							func(cx *core.Scope, cp func() bili.TaskCheckpointProgress, _ func() int) core.Node {
								return hStack(
									core.Style{Gap: 8, AlignItems: core.AlignCenter},
									core.Text{
										ContentFunc: func() string { return checkpointDisplayName(cp()) },
										Style:       winTypeCaption.Merge(core.Style{FlexGrow: 1}),
										StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextSecondary} },
									},
									core.Text{
										ContentFunc: func() string {
											c := cp()
											return locales.TaskCountLabel(cx, formatNum(c.CurValue), formatNum(c.LimitValue))
										},
										Style:     winTypeCaption.Merge(core.Style{FontVariant: core.FontTabularNums}),
										StyleFunc: func() core.Style { return core.Style{Color: winTokens(cx).TextTertiary} },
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
										Style:     winTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold}),
										StyleFunc: func() core.Style { return core.Style{Color: winTokens(cx).AccentText} },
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

// winContentDialog renders a WinUI 3 ContentDialog with surface backdrop, 8pt radius, and separated footer bar.
func winContentDialog(cx *core.Scope, open func() bool, onOpenChange func(bool, base.Reason), titleFunc, descFunc func() string, width core.Points, testID string, body []core.Node, footer []core.Node) core.Node {
	return base.Dialog{
		Open:         open,
		OnOpenChange: onOpenChange,
		LabelFunc:    titleFunc,
		TestID:       testID,
		BackdropStyleFunc: func() core.Style {
			return core.Style{Background: winTokens(cx).SmokeScrim}
		},
		PopupStyle: core.Style{
			Width:        core.Pt(width),
			MaxWidth:     core.Pct(92),
			CornerRadius: 8,
			BorderWidth:  1,
			Overflow:     core.Hidden,
			Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 16}, Blur: 32, Color: core.RGBA(0x000000, 0.28)}},
		},
		PopupStyleFunc: func() core.Style {
			t := winTokens(cx)
			return core.Style{Background: t.DialogSurface, BorderColor: t.CardStroke, Color: t.TextPrimary}
		},
		Children: []core.Node{
			vStack(
				core.Style{Padding: core.All(24), Gap: 12},
				core.Show{
					When: func() bool { return titleFunc != nil },
					Then: func(cx *core.Scope) core.Node {
						return core.Text{
							ContentFunc: titleFunc,
							Style:       winTypeSubtitle,
							StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextPrimary} },
						}
					},
				},
				core.Show{
					When: func() bool { return descFunc != nil && descFunc() != "" },
					Then: func(cx *core.Scope) core.Node {
						return core.Text{
							ContentFunc: descFunc,
							Style:       winTypeBody,
							StyleFunc:   func() core.Style { return core.Style{Color: winTokens(cx).TextSecondary} },
						}
					},
				},
				vStack(core.Style{Gap: 8}, body...),
			),
			core.Show{
				When: func() bool { return len(footer) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Direction:      core.Row,
							JustifyContent: core.JustifyEnd,
							AlignItems:     core.AlignCenter,
							Gap:            8,
							Padding:        core.Symmetric(16, 24),
							Borders:        core.Edges{Top: 1},
						},
						StyleFunc: func() core.Style {
							t := winTokens(cx)
							return core.Style{Background: t.DialogFooterSurface, BorderColor: t.DividerStroke}
						},
						Children: footer,
					}
				},
			},
		},
	}
}
