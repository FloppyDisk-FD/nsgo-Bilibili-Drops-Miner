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

// adwPalette holds GNOME / libadwaita 1.5+ named color tokens.
type adwPalette struct {
	WindowBg     core.Color
	WindowFg     core.Color
	HeaderBg     core.Color
	HeaderBorder core.Color
	CardBg       core.Color
	CardBorder   core.Color
	CardShade    core.Color
	ViewBg       core.Color
	DialogBg     core.Color
	Divider      core.Color
	DimLabel     core.Color

	ButtonBg       core.Color
	ButtonHoverBg  core.Color
	ButtonActiveBg core.Color
	FlatHoverBg    core.Color
	FlatActiveBg   core.Color
	TroughBg       core.Color
	KnobBg         core.Color

	AccentBg      core.Color
	AccentHoverBg core.Color
	AccentFg      core.Color
	AccentText    core.Color

	DestructiveBg   core.Color
	DestructiveSoft core.Color
	DestructiveFg   core.Color
	DestructiveText core.Color

	SuccessBg   core.Color
	SuccessSoft core.Color
	SuccessText core.Color

	WarningSoft core.Color
	WarningText core.Color
}

func adwTokens(cx *core.Scope) adwPalette {
	dark := cx.Dark()
	accent := core.RGB(0x3584E4) // GNOME Blue 3
	if sys := cx.Env().AccentColor(); sys != 0 {
		accent = sys
	}

	if dark {
		return adwPalette{
			WindowBg:        core.RGB(0x242424),
			WindowFg:        core.RGB(0xFFFFFF),
			HeaderBg:        core.RGB(0x303030),
			HeaderBorder:    core.RGBA(0xFFFFFF, 0.08),
			CardBg:          core.RGBA(0xFFFFFF, 0.08),
			CardBorder:      core.RGBA(0xFFFFFF, 0.07),
			CardShade:       core.RGBA(0x000000, 0.36),
			ViewBg:          core.RGB(0x1E1E1E),
			DialogBg:        core.RGB(0x383838),
			Divider:         core.RGBA(0xFFFFFF, 0.08),
			DimLabel:        core.RGBA(0xFFFFFF, 0.58),
			ButtonBg:        core.RGBA(0xFFFFFF, 0.10),
			ButtonHoverBg:   core.RGBA(0xFFFFFF, 0.15),
			ButtonActiveBg:  core.RGBA(0xFFFFFF, 0.22),
			FlatHoverBg:     core.RGBA(0xFFFFFF, 0.07),
			FlatActiveBg:    core.RGBA(0xFFFFFF, 0.14),
			TroughBg:        core.RGBA(0xFFFFFF, 0.16),
			KnobBg:          core.RGB(0xFFFFFF),
			AccentBg:        accent,
			AccentHoverBg:   accent.Faded(0.88),
			AccentFg:        core.RGB(0xFFFFFF),
			AccentText:      core.RGB(0x78AEED),
			DestructiveBg:   core.RGB(0xC01C28),
			DestructiveSoft: core.RGBA(0xFF7B63, 0.18),
			DestructiveFg:   core.RGB(0xFFFFFF),
			DestructiveText: core.RGB(0xFF7B63),
			SuccessBg:       core.RGB(0x26A269),
			SuccessSoft:     core.RGBA(0x8FF0A4, 0.16),
			SuccessText:     core.RGB(0x8FF0A4),
			WarningSoft:     core.RGBA(0xF8E45C, 0.16),
			WarningText:     core.RGB(0xF8E45C),
		}
	}

	return adwPalette{
		WindowBg:        core.RGB(0xFAFAFA),
		WindowFg:        core.RGBA(0x000000, 0.82),
		HeaderBg:        core.RGB(0xFFFFFF),
		HeaderBorder:    core.RGBA(0x000000, 0.10),
		CardBg:          core.RGB(0xFFFFFF),
		CardBorder:      core.RGBA(0x000000, 0.08),
		CardShade:       core.RGBA(0x000000, 0.07),
		ViewBg:          core.RGB(0xFFFFFF),
		DialogBg:        core.RGB(0xFAFAFA),
		Divider:         core.RGBA(0x000000, 0.08),
		DimLabel:        core.RGBA(0x000000, 0.55),
		ButtonBg:        core.RGBA(0x000000, 0.08),
		ButtonHoverBg:   core.RGBA(0x000000, 0.12),
		ButtonActiveBg:  core.RGBA(0x000000, 0.18),
		FlatHoverBg:     core.RGBA(0x000000, 0.06),
		FlatActiveBg:    core.RGBA(0x000000, 0.12),
		TroughBg:        core.RGBA(0x000000, 0.14),
		KnobBg:          core.RGB(0xFFFFFF),
		AccentBg:        accent,
		AccentHoverBg:   accent.Faded(0.88),
		AccentFg:        core.RGB(0xFFFFFF),
		AccentText:      core.RGB(0x1C71D8),
		DestructiveBg:   core.RGB(0xE01B24),
		DestructiveSoft: core.RGBA(0xE01B24, 0.12),
		DestructiveFg:   core.RGB(0xFFFFFF),
		DestructiveText: core.RGB(0xC01C28),
		SuccessBg:       core.RGB(0x2EC27E),
		SuccessSoft:     core.RGBA(0x2EC27E, 0.14),
		SuccessText:     core.RGB(0x1B8553),
		WarningSoft:     core.RGBA(0xE5A50A, 0.15),
		WarningText:     core.RGB(0x9C6E03),
	}
}

// GNOME / libadwaita typography styles (Cantarell / Adwaita Sans scale).
var (
	adwTypeTitle      = core.Style{FontSize: 15, LineHeight: 20, FontWeight: core.FontWeightBold}
	adwTypeHeading    = core.Style{FontSize: 15, LineHeight: 20, FontWeight: core.FontWeightBold}
	adwTypeBody       = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightNormal}
	adwTypeBodyStrong = core.Style{FontSize: 14, LineHeight: 20, FontWeight: core.FontWeightSemibold}
	adwTypeCaption    = core.Style{FontSize: 12, LineHeight: 16, FontWeight: core.FontWeightNormal}
)

var (
	adwCurveEaseOut = core.Curve{X1: 0.2, Y1: 0.0, X2: 0.0, Y2: 1.0} // AdwEaseOutCubic feel
	adwSpringSwitch = core.SpringConfig{Stiffness: 480, Damping: 34, Mass: 1}
)

type adwBtnKind uint8

const (
	adwBtnRegular adwBtnKind = iota
	adwBtnSuggested
	adwBtnDestructive
	adwBtnFlat
)

// adwButton renders a GNOME / libadwaita button (6pt radius or pill, suggested/destructive/regular/flat).
func adwButton(cx *core.Scope, textFunc func() string, icon func() *core.SVG, kind adwBtnKind, pill bool, disabled, busy func() bool, testID string, onPress func()) core.Node {
	scale := core.NewAnimatedValue(cx, 1.0)
	animatePress := func(down bool) {
		target := 1.0
		if down {
			target = 0.98
		}
		if cx.Env().ReduceMotion() {
			scale.Set(target)
			return
		}
		ui.Timing(cx, scale, target, core.TimingConfig{Duration: 120 * time.Millisecond, Easing: core.BezierEasing(adwCurveEaseOut)})
	}

	radius := core.Points(6)
	padH := core.Points(14)
	if pill {
		radius = 18
		padH = 18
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
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            7,
			MinHeight:      core.Pt(34),
			Padding:        core.Symmetric(6, padH),
			CornerRadius:   radius,
			Cursor:         core.CursorPointer,
			Transition: core.Transition{
				Properties: core.TransitionBackground,
				Duration:   150 * time.Millisecond,
				Easing:     adwCurveEaseOut,
			},
			Animated: &core.AnimatedStyle{Scale: scale},
		},
		StyleFunc: func() core.Style {
			t := adwTokens(cx)
			switch kind {
			case adwBtnSuggested:
				return core.Style{
					Background: t.AccentBg,
					Color:      t.AccentFg,
					Hover:      &core.Style{Background: t.AccentHoverBg},
					Active:     &core.Style{Background: t.AccentBg.Faded(0.78)},
					Disabled:   &core.Style{Opacity: core.Alpha(0.45)},
				}
			case adwBtnDestructive:
				return core.Style{
					Background: t.DestructiveSoft,
					Color:      t.DestructiveText,
					Hover:      &core.Style{Background: t.DestructiveBg.Faded(0.24)},
					Active:     &core.Style{Background: t.DestructiveBg.Faded(0.32)},
					Disabled:   &core.Style{Opacity: core.Alpha(0.45)},
				}
			case adwBtnFlat:
				return core.Style{
					Background: core.Transparent,
					Color:      t.WindowFg,
					Hover:      &core.Style{Background: t.FlatHoverBg},
					Active:     &core.Style{Background: t.FlatActiveBg},
					Disabled:   &core.Style{Opacity: core.Alpha(0.45)},
				}
			default: // adwBtnRegular
				return core.Style{
					Background: t.ButtonBg,
					Color:      t.WindowFg,
					Hover:      &core.Style{Background: t.ButtonHoverBg},
					Active:     &core.Style{Background: t.ButtonActiveBg},
					Disabled:   &core.Style{Opacity: core.Alpha(0.45)},
				}
			}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return busy != nil && busy() },
				Then: func(cx *core.Scope) core.Node {
					return ui.Spinner{Size: 15}
				},
				Else: func(cx *core.Scope) core.Node {
					if icon == nil {
						return nil
					}
					return core.Icon{
						SVGFunc: icon,
						Style:   core.Style{Width: core.Pt(16), Height: core.Pt(16)},
					}
				},
			},
			core.Show{
				When: func() bool { return textFunc != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: textFunc,
						Style:       adwTypeBodyStrong,
					}
				},
			},
		},
	}
}

func adwFlatIconButton(cx *core.Scope, icon func() *core.SVG, labelFunc func() string, disabled func() bool, testID string, onPress func()) core.Node {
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
			Width:          core.Pt(34),
			Height:         core.Pt(34),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			CornerRadius:   6,
			Cursor:         core.CursorPointer,
			Transition: core.Transition{
				Properties: core.TransitionBackground,
				Duration:   150 * time.Millisecond,
				Easing:     adwCurveEaseOut,
			},
		},
		StyleFunc: func() core.Style {
			t := adwTokens(cx)
			return core.Style{
				Background: core.Transparent,
				Color:      t.WindowFg,
				Hover:      &core.Style{Background: t.FlatHoverBg},
				Active:     &core.Style{Background: t.FlatActiveBg},
				Disabled:   &core.Style{Opacity: core.Alpha(0.4)},
			}
		},
		Children: []core.Node{
			core.Icon{
				SVGFunc: icon,
				Style:   core.Style{Width: core.Pt(16), Height: core.Pt(16)},
			},
		},
	}
}

// adwSwitch renders an authentic libadwaita GtkSwitch (48x26 pill track, 20x20 white circular knob).
func adwSwitch(cx *core.Scope, checked func() bool, onChange func(bool), labelFunc func() string, testID string) core.Node {
	start := 0.0
	shown := core.Untracked(cx, checked)
	if shown {
		start = 1
	}
	anim := core.NewAnimatedValue(cx, start)
	knobX := core.Interpolate(anim, core.Interpolation{Input: []float64{0, 1}, Output: []float64{0, 22}})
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
			ui.Spring(cx, anim, to, adwSpringSwitch)
		}
	})

	return base.Switch{
		Checked:   checked,
		OnChange:  onChange,
		LabelFunc: labelFunc,
		TestID:    testID,
		Style: core.Style{
			Cursor: core.CursorPointer,
		},
		TrackStyle: core.Style{
			Width:          core.Pt(48),
			Height:         core.Pt(26),
			CornerRadius:   13,
			Padding:        core.All(3),
			JustifyContent: core.JustifyCenter,
			Transition: core.Transition{
				Properties: core.TransitionBackground,
				Duration:   180 * time.Millisecond,
				Easing:     adwCurveEaseOut,
			},
		},
		TrackStyleFunc: func() core.Style {
			t := adwTokens(cx)
			if checked() {
				return core.Style{Background: t.AccentBg}
			}
			return core.Style{Background: t.TroughBg}
		},
		ThumbStyle: core.Style{
			Width:        core.Pt(20),
			Height:       core.Pt(20),
			CornerRadius: 10,
			Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 1}, Blur: 3, Color: core.RGBA(0x000000, 0.25)}},
		},
		ThumbStyleFunc: func() core.Style {
			return core.Style{
				Background: adwTokens(cx).KnobBg,
				Animated:   &core.AnimatedStyle{TranslateX: knobX},
			}
		},
	}
}

// adwEntry renders a GNOME GtkEntry with subtle accent focus border.
func adwEntry(cx *core.Scope, value func() string, onChange func(string), placeholderFunc, labelFunc func() string, masked bool, testID string) core.Node {
	return core.View{
		Style: core.Style{
			MinHeight:      core.Pt(36),
			CornerRadius:   6,
			BorderWidth:    1,
			Padding:        core.Symmetric(6, 10),
			JustifyContent: core.JustifyCenter,
			Transition: core.Transition{
				Properties: core.TransitionBorder | core.TransitionBackground,
				Duration:   150 * time.Millisecond,
				Easing:     adwCurveEaseOut,
			},
		},
		StyleFunc: func() core.Style {
			t := adwTokens(cx)
			return core.Style{
				Background:  t.ButtonBg.Faded(0.65),
				BorderColor: core.Transparent,
				FocusWithin: &core.Style{
					Background:  t.ViewBg,
					BorderWidth: 2,
					BorderColor: t.AccentBg,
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
				Style:           adwTypeBody.Merge(core.Style{Width: core.Pct(100)}),
				StyleFunc: func() core.Style {
					t := adwTokens(cx)
					return core.Style{Color: t.WindowFg, PlaceholderColor: t.DimLabel}
				},
			},
		},
	}
}

// adwSpinBox renders a GNOME linked spin button control inside an AdwSpinRow.
func adwSpinBox(cx *core.Scope, val func() float64, onChange func(float64), minV, maxV, step float64, testID string) core.Node {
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
			CornerRadius: 6,
			Overflow:     core.Hidden,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: adwTokens(cx).ButtonBg}
		},
		Children: []core.Node{
			base.Button{
				Label:   "-",
				OnPress: func(core.PressEvent) { dec() },
				Style:   core.Style{Width: core.Pt(30), Height: core.Pt(32), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Cursor: core.CursorPointer},
				StyleFunc: func() core.Style {
					t := adwTokens(cx)
					return core.Style{Color: t.WindowFg, Hover: &core.Style{Background: t.ButtonHoverBg}}
				},
				Children: []core.Node{core.Text{Content: "−", Style: adwTypeBodyStrong}},
			},
			core.Text{
				ContentFunc: func() string { return fmt.Sprintf("%.0f", val()) },
				Style:       adwTypeBody.Merge(core.Style{MinWidth: core.Pt(42), TextAlign: core.TextAlignCenter, FontVariant: core.FontTabularNums}),
				StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).WindowFg} },
			},
			base.Button{
				Label:   "+",
				OnPress: func(core.PressEvent) { inc() },
				Style:   core.Style{Width: core.Pt(30), Height: core.Pt(32), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Cursor: core.CursorPointer},
				StyleFunc: func() core.Style {
					t := adwTokens(cx)
					return core.Style{Color: t.WindowFg, Hover: &core.Style{Background: t.ButtonHoverBg}}
				},
				Children: []core.Node{core.Text{Content: "+", Style: adwTypeBodyStrong}},
			},
		},
	}
}

// adwPreferencesGroup renders an AdwPreferencesGroup with bold heading and a .boxed-list card container.
func adwPreferencesGroup(cx *core.Scope, titleFunc func() string, headerTrailing core.Node, rows ...core.Node) core.Node {
	divided := make([]core.Node, 0, len(rows)*2)
	for i, r := range rows {
		if i > 0 {
			divided = append(divided, core.View{
				Style:     core.Style{Height: core.Pt(1), Width: core.Pct(100)},
				StyleFunc: func() core.Style { return core.Style{Background: adwTokens(cx).Divider} },
			})
		}
		divided = append(divided, r)
	}

	headerChildren := []core.Node{
		core.Text{
			ContentFunc: titleFunc,
			Style:       adwTypeHeading.Merge(core.Style{FlexGrow: 1}),
			StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).WindowFg} },
		},
	}
	if headerTrailing != nil {
		headerChildren = append(headerChildren, headerTrailing)
	}

	return vStack(
		core.Style{Gap: 10, Width: core.Pct(100)},
		hStack(core.Style{Gap: 8, AlignItems: core.AlignCenter, Padding: core.Symmetric(0, 2)}, headerChildren...),
		core.View{
			Style: core.Style{
				CornerRadius: 12,
				BorderWidth:  1,
				Overflow:     core.Hidden,
				Width:        core.Pct(100),
			},
			StyleFunc: func() core.Style {
				t := adwTokens(cx)
				return core.Style{
					Background:  t.CardBg,
					BorderColor: t.CardBorder,
					Shadows:     []core.BoxShadow{{Offset: core.Point{Y: 1}, Blur: 3, Color: t.CardShade}},
				}
			},
			Children: divided,
		},
	)
}

// adwActionRow renders an AdwActionRow inside a .boxed-list.
func adwActionRow(cx *core.Scope, icon func() *core.SVG, titleFunc, subtitleFunc func() string, suffix core.Node, below core.Node, onPress func(), testID string) core.Node {
	topItems := make([]core.Node, 0, 3)
	if icon != nil {
		topItems = append(topItems, core.Icon{
			SVGFunc: icon,
			Style:   core.Style{Width: core.Pt(18), Height: core.Pt(18)},
			StyleFunc: func() core.Style {
				return core.Style{Color: adwTokens(cx).DimLabel}
			},
		})
	}

	labelChildren := []core.Node{
		core.Text{
			ContentFunc: titleFunc,
			Style:       adwTypeBody,
			StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).WindowFg} },
		},
	}
	if subtitleFunc != nil {
		labelChildren = append(labelChildren, core.Text{
			ContentFunc: subtitleFunc,
			Style:       adwTypeCaption,
			StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).DimLabel} },
		})
	}
	topItems = append(topItems, vStack(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 2}, labelChildren...))
	if suffix != nil {
		topItems = append(topItems, suffix)
	}

	rowChildren := []core.Node{
		hStack(core.Style{Gap: 12, AlignItems: core.AlignCenter}, topItems...),
	}
	if below != nil {
		rowChildren = append(rowChildren, below)
	}

	rowStyle := core.Style{
		MinHeight: core.Pt(52),
		Padding:   core.Symmetric(11, 14),
		Gap:       8,
		JustifyContent: core.JustifyCenter,
		Transition: core.Transition{
			Properties: core.TransitionBackground,
			Duration:   150 * time.Millisecond,
			Easing:     adwCurveEaseOut,
		},
	}

	if onPress != nil {
		return base.Button{
			TestID:    testID,
			LabelFunc: titleFunc,
			OnPress:   func(core.PressEvent) { onPress() },
			Style:     rowStyle.Merge(core.Style{Cursor: core.CursorPointer}),
			StyleFunc: func() core.Style {
				t := adwTokens(cx)
				return core.Style{
					Hover:  &core.Style{Background: t.FlatHoverBg},
					Active: &core.Style{Background: t.FlatActiveBg},
				}
			},
			Children: rowChildren,
		}
	}

	return core.View{
		TestID:   testID,
		Style:    rowStyle,
		Children: rowChildren,
	}
}

// adwProgressBar renders a GNOME GtkProgressBar (6pt rounded trough + accent indicator with indeterminate pulse).
func adwProgressBar(cx *core.Scope, value func() float32, indeterminate func() bool, labelFunc func() string, testID string) core.Node {
	pulse := core.NewAnimatedValue(cx, 0.0)
	pulseX := core.Interpolate(pulse, core.Interpolation{Input: []float64{0, 0.5, 1}, Output: []float64{0, 480, 0}})

	cx.Effect(func() {
		indet := indeterminate != nil && indeterminate()
		if !indet || cx.Env().ReduceMotion() {
			pulse.Set(0.25)
			return
		}
		pulse.Set(0)
		run := cx.StartAnimation(core.Loop(core.AtFrameRate(
			core.Timing(pulse, 1.0, core.TimingConfig{
				Duration: 1800 * time.Millisecond,
				Easing:   core.BezierEasing(core.EaseInOut),
			}), 60,
		), 0), nil)
		cx.Cleanup(func() { run.Stop() })
	})

	return base.Progress{
		Value:         value,
		Indeterminate: indeterminate,
		LabelFunc:     labelFunc,
		TestID:        testID,
		Style:         core.Style{Width: core.Pct(100), Height: core.Pt(6)},
		TrackStyle:    core.Style{Width: core.Pct(100), Height: core.Pt(6), CornerRadius: 3, Overflow: core.Hidden},
		TrackStyleFunc: func() core.Style {
			return core.Style{Background: adwTokens(cx).TroughBg}
		},
		IndicatorStyle: core.Style{Height: core.Pt(6), CornerRadius: 3},
		IndicatorStyleFunc: func() core.Style {
			s := core.Style{Background: adwTokens(cx).AccentBg}
			if indeterminate != nil && indeterminate() {
				s.Width = core.Pt(140)
				if !cx.Env().ReduceMotion() {
					s.Animated = &core.AnimatedStyle{TranslateX: pulseX}
				}
			}
			return s
		},
	}
}

func (s *AppState) adwAccountPill(cx *core.Scope) core.Node {
	return core.View{
		TestID: "account-badge",
		Style: core.Style{
			Padding:      core.Symmetric(3, 10),
			CornerRadius: 12,
		},
		StyleFunc: func() core.Style {
			t := adwTokens(cx)
			switch s.account.Get().kind {
			case accountValid:
				return core.Style{Background: t.SuccessSoft, Color: t.SuccessText}
			case accountInvalid:
				return core.Style{Background: t.DestructiveSoft, Color: t.DestructiveText}
			case accountChecking, accountError:
				return core.Style{Background: t.WarningSoft, Color: t.WarningText}
			default:
				return core.Style{Background: t.ButtonBg, Color: t.DimLabel}
			}
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return s.accountBadgeText(cx) },
				Style:       adwTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold}),
			},
		},
	}
}

func (s *AppState) adwRunStatusPill(cx *core.Scope) core.Node {
	return core.Show{
		When: func() bool { return s.running.Get() || s.stopping.Get() },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "run-status-badge",
				Style: core.Style{
					Padding:      core.Symmetric(3, 10),
					CornerRadius: 12,
				},
				StyleFunc: func() core.Style {
					t := adwTokens(cx)
					if s.stopping.Get() {
						return core.Style{Background: t.WarningSoft, Color: t.WarningText}
					}
					return core.Style{Background: t.AccentBg, Color: t.AccentFg}
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string {
							if s.stopping.Get() {
								return locales.StatusStopping(cx)
							}
							return locales.StatusRunning(cx)
						},
						Style: adwTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold}),
					},
				},
			}
		},
	}
}

// buildAdwaitaShell renders the single-page GNOME / libadwaita window with AdwHeaderBar + AdwClamp + .boxed-list groups.
func (s *AppState) buildAdwaitaShell(cx *core.Scope) core.Node {
	headerBar := core.View{
		TestID: "adw-headerbar",
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			MinHeight:  core.Pt(48),
			Padding:    core.Symmetric(6, 12),
			Gap:        8,
			Borders:    core.Edges{Bottom: 1},
		},
		StyleFunc: func() core.Style {
			t := adwTokens(cx)
			return core.Style{Background: t.HeaderBg, BorderColor: t.HeaderBorder}
		},
		Children: []core.Node{
			// Leading primary controls (.pill suggested/destructive)
			adwButton(cx, func() string { return locales.StartBtn(cx) }, lucide.Play, adwBtnSuggested, true,
				func() bool { return s.running.Get() || s.stopping.Get() }, nil, "start-btn", s.StartMiner),
			adwButton(cx, func() string { return locales.StopBtn(cx) }, lucide.Square, adwBtnDestructive, true,
				func() bool { return !s.running.Get() && !s.stopping.Get() }, s.stopping.Get, "stop-btn", s.StopMiner),
			spacer(),
			// Centered AdwWindowTitle
			vStack(
				core.Style{AlignItems: core.AlignCenter, Gap: 1},
				core.Text{
					ContentFunc: func() string { return locales.AppTitle(cx) },
					Style:       adwTypeTitle,
					StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).WindowFg} },
				},
				hStack(
					core.Style{Gap: 6, AlignItems: core.AlignCenter},
					s.adwAccountPill(cx),
					s.adwRunStatusPill(cx),
				),
			),
			spacer(),
			// Trailing flat icon buttons
			adwFlatIconButton(cx, lucide.RefreshCw, func() string { return locales.RefreshTasksBtn(cx) }, nil, "header-refresh-btn", func() { s.RefreshTasks(true) }),
			adwFlatIconButton(cx, lucide.FolderOpen, func() string { return locales.LoadConfigBtn(cx) }, nil, "load-config-btn", s.LoadConfigDialog),
			adwFlatIconButton(cx, lucide.Save, func() string { return locales.SaveConfigBtn(cx) }, nil, "save-config-btn", s.SaveConfigDialog),
			adwFlatIconButton(cx, lucide.Info, func() string { return locales.About(cx) }, nil, "about-btn", func() { s.aboutOpen.Set(true) }),
		},
	}

	// AdwClamp centered content (MaxWidth 740pt)
	clampedContent := core.View{
		TestID: "adw-clamp",
		Style: core.Style{
			Width:    core.Pct(100),
			MaxWidth: core.Pt(740),
			Padding:  core.Edges{Top: 22, Bottom: 32, Left: 18, Right: 18},
			Gap:      22,
		},
		Children: []core.Node{
			// Running banner card (visible when active or watch time reported)
			core.Show{
				When: func() bool { return s.running.Get() || s.liveWatchText.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							CornerRadius: 12,
							BorderWidth:  1,
							Padding:      core.Symmetric(12, 16),
							Gap:          8,
						},
						StyleFunc: func() core.Style {
							t := adwTokens(cx)
							return core.Style{
								Background:  t.CardBg,
								BorderColor: t.CardBorder,
								Shadows:     []core.BoxShadow{{Offset: core.Point{Y: 1}, Blur: 3, Color: t.CardShade}},
							}
						},
						Children: []core.Node{
							hStack(
								core.Style{Gap: 10, AlignItems: core.AlignCenter},
								s.adwRunStatusPill(cx),
								core.Show{
									When: func() bool { return s.liveWatchText.Get() != "" },
									Then: func(cx *core.Scope) core.Node {
										return core.Text{
											ContentFunc: s.liveWatchText.Get,
											Style:       adwTypeCaption,
											StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).DimLabel} },
											TestID:      "live-watch-time",
										}
									},
								},
							),
							core.Show{
								When: s.running.Get,
								Then: func(cx *core.Scope) core.Node {
									return adwProgressBar(cx, nil, func() bool { return true }, func() string { return locales.StatusRunning(cx) }, "miner-progress")
								},
							},
						},
					}
				},
			},

			// 1. Account & Targets (AdwPreferencesGroup)
			adwPreferencesGroup(
				cx,
				func() string { return locales.SectionAccount(cx) },
				nil,
				adwActionRow(
					cx,
					lucide.Key,
					func() string { return locales.CookieLabel(cx) },
					func() string { return s.accountBadgeText(cx) },
					hStack(
						core.Style{Gap: 6},
						adwFlatIconButton(cx, func() *core.SVG {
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
						adwButton(cx, func() string { return locales.QrLogin(cx) }, lucide.QrCode, adwBtnSuggested, false, nil, nil, "qr-login-btn", s.OpenQRLogin),
						adwButton(cx, func() string { return locales.AutoFetch(cx) }, lucide.Globe, adwBtnRegular, false, nil, nil, "cookie-auto-btn", func() { s.OpenWebHelper(webModeCookie) }),
					),
					core.Show{
						When: s.cookieVisible.Get,
						Then: func(cx *core.Scope) core.Node {
							return adwEntry(cx, s.cookie.Get, s.cookie.Set,
								func() string { return locales.CookiePlaceholder(cx) },
								func() string { return locales.CookieLabel(cx) }, false, "cookie-input")
						},
						Else: func(cx *core.Scope) core.Node {
							return adwEntry(cx, s.cookie.Get, s.cookie.Set,
								func() string { return locales.CookiePlaceholder(cx) },
								func() string { return locales.CookieLabel(cx) }, true, "cookie-input")
						},
					},
					nil, "",
				),
				adwActionRow(
					cx,
					lucide.Tv,
					func() string { return locales.RoomsLabel(cx) },
					nil,
					adwButton(cx, func() string { return locales.AutoFetch(cx) }, lucide.Globe, adwBtnRegular, false, nil, nil, "room-auto-btn", func() { s.OpenWebHelper(webModeRoom) }),
					adwEntry(cx, s.roomsText.Get, s.roomsText.Set,
						func() string { return locales.RoomsPlaceholder(cx) },
						func() string { return locales.RoomsLabel(cx) }, false, "rooms-input"),
					nil, "",
				),
				adwActionRow(
					cx,
					lucide.Gift,
					func() string { return locales.TaskIdsLabel(cx) },
					nil,
					hStack(
						core.Style{Gap: 6},
						adwButton(cx, func() string { return locales.TaskMode1(cx) }, nil, adwBtnSuggested, false, nil, s.mode1Loading.Get, "task-mode1-btn", s.AutoFetchTaskIDsMode1),
						adwButton(cx, func() string { return locales.TaskMode2(cx) }, lucide.Globe, adwBtnRegular, false, nil, nil, "task-mode2-btn", func() { s.OpenWebHelper(webModeTask) }),
					),
					adwEntry(cx, s.taskIDsText.Get, s.taskIDsText.Set,
						func() string { return locales.TaskIdsPlaceholder(cx) },
						func() string { return locales.TaskIdsLabel(cx) }, false, "task-ids-input"),
					nil, "",
				),
				adwActionRow(
					cx,
					lucide.Bell,
					func() string { return locales.NotifyUrlsLabel(cx) },
					nil,
					nil,
					adwEntry(cx, s.notifyURLsText.Get, s.notifyURLsText.Set,
						func() string { return locales.NotifyUrlsPlaceholder(cx) },
						func() string { return locales.NotifyUrlsLabel(cx) }, false, "notify-urls-input"),
					nil, "",
				),
			),

			// 2. Tasks & Rewards (AdwPreferencesGroup)
			adwPreferencesGroup(
				cx,
				func() string { return locales.TaskProgressTitle(cx) },
				hStack(
					core.Style{Gap: 6},
					adwButton(cx, func() string { return locales.ClaimRewardsBtn(cx) }, lucide.Gift, adwBtnSuggested, false, nil, s.claiming.Get, "claim-rewards-btn", func() { s.ClaimRewards(false, nil, "") }),
					adwButton(cx, func() string { return locales.RefreshTasksBtn(cx) }, lucide.RefreshCw, adwBtnRegular, false, nil, s.tasksRefreshing.Get, "refresh-tasks-btn", func() { s.RefreshTasks(true) }),
				),
				adwActionRow(
					cx,
					lucide.Gift,
					func() string { return locales.AutoClaimLabel(cx) },
					func() string { return locales.AutoClaimHint(cx) },
					adwSwitch(cx, s.autoClaimRewards.Get, s.autoClaimRewards.Set, func() string { return locales.AutoClaimLabel(cx) }, "auto-claim-switch"),
					nil, nil, "",
				),
				core.View{
					Style: core.Style{Padding: core.All(14), Gap: 10},
					Children: []core.Node{
						core.Show{
							When: func() bool { return len(s.tasks.Get()) > 0 },
							Then: func(cx *core.Scope) core.Node {
								return vStack(
									core.Style{Gap: 10},
									core.Each(
										s.tasks.Get,
										func(t bili.TaskProgress) string { return t.TaskID + ":" + t.TaskName },
										func(cx *core.Scope, item func() bili.TaskProgress, _ func() int) core.Node {
											return s.buildAdwTaskItem(cx, item)
										},
									),
								)
							},
							Else: func(cx *core.Scope) core.Node {
								return core.Text{
									ContentFunc: func() string {
										if txt := s.taskText.Get(); txt != "" {
											return txt
										}
										return locales.TasksEmptyHint(cx)
									},
									Style:     core.Style{FontSize: 12, LineHeight: 18, FontFamily: "monospace"},
									StyleFunc: func() core.Style { return core.Style{Color: adwTokens(cx).DimLabel} },
									TestID:    "task-progress-text",
								}
							},
						},
					},
				},
			),

			// 3. Parameters (AdwPreferencesGroup)
			adwPreferencesGroup(
				cx,
				func() string { return locales.SectionParams(cx) },
				nil,
				adwActionRow(cx, lucide.SlidersHorizontal, func() string { return locales.ThreadsLabel(cx) }, nil,
					adwSpinBox(cx, s.threads.Get, s.threads.Set, 1, float64(config.MaxThreadCount), 1, "threads-input"),
					nil, nil, ""),
				adwActionRow(cx, lucide.RotateCw, func() string { return locales.ReconnectDelayLabel(cx) }, nil,
					adwSpinBox(cx, s.reconnectDelay.Get, s.reconnectDelay.Set, 1, 300, 1, "reconnect-input"),
					nil, nil, ""),
				adwActionRow(cx, lucide.Clock, func() string { return locales.TaskIntervalLabel(cx) }, nil,
					adwSpinBox(cx, s.taskInterval.Get, s.taskInterval.Set, 10, 600, 1, "task-interval-input"),
					nil, nil, ""),
				adwActionRow(cx, lucide.Terminal, func() string { return locales.VerboseLabel(cx) }, nil,
					adwSwitch(cx, s.verbose.Get, s.verbose.Set, func() string { return locales.VerboseLabel(cx) }, "verbose-switch"),
					nil, nil, ""),
				adwActionRow(cx, lucide.Bell, func() string { return locales.DisableTaskNotifyLabel(cx) }, nil,
					adwSwitch(cx, s.disableTaskNotify.Get, s.disableTaskNotify.Set, func() string { return locales.DisableTaskNotifyLabel(cx) }, "disable-notify-switch"),
					nil, nil, ""),
			),

			// 4. Logs (AdwPreferencesGroup)
			adwPreferencesGroup(
				cx,
				func() string { return locales.SectionLogs(cx) },
				adwButton(cx, func() string { return locales.ClearLogsBtn(cx) }, lucide.Trash, adwBtnDestructive, false, nil, nil, "clear-logs-btn", s.ClearLogs),
				core.View{
					Style: core.Style{Padding: core.All(12), MaxHeight: core.Pt(240), Overflow: core.Hidden},
					StyleFunc: func() core.Style {
						return core.Style{Background: adwTokens(cx).ViewBg}
					},
					Children: []core.Node{
						core.Scroll{
							Style: core.Style{FlexGrow: 1, MaxHeight: core.Pt(216)},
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
									StyleFunc: func() core.Style { return core.Style{Color: adwTokens(cx).DimLabel} },
									TestID:    "log-content",
								},
							},
						},
					},
				},
			),
		},
	}

	return core.View{
		TestID: "adw-shell",
		Style:  core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		StyleFunc: func() core.Style {
			t := adwTokens(cx)
			return core.Style{Background: t.WindowBg, Color: t.WindowFg}
		},
		Children: []core.Node{
			headerBar,
			core.Scroll{
				Style: core.Style{FlexGrow: 1},
				Children: []core.Node{
					core.View{
						Style:    core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
						Children: []core.Node{clampedContent},
					},
				},
			},
		},
	}
}

func (s *AppState) buildAdwTaskItem(cx *core.Scope, get func() bili.TaskProgress) core.Node {
	return core.View{
		Style: core.Style{
			Padding:      core.Symmetric(10, 12),
			CornerRadius: 8,
			Gap:          8,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: adwTokens(cx).ButtonBg.Faded(0.55)}
		},
		Children: []core.Node{
			hStack(
				core.Style{AlignItems: core.AlignCenter, Gap: 8},
				core.Text{
					ContentFunc: func() string { return get().TaskName },
					Style:       adwTypeBodyStrong.Merge(core.Style{FlexGrow: 1}),
					StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).WindowFg} },
				},
				core.Text{
					ContentFunc: func() string {
						t := get()
						return locales.TaskCountLabel(cx, formatNum(t.CurValue), formatNum(t.LimitValue))
					},
					Style:     adwTypeCaption.Merge(core.Style{FontVariant: core.FontTabularNums}),
					StyleFunc: func() core.Style { return core.Style{Color: adwTokens(cx).DimLabel} },
				},
				core.View{
					Style: core.Style{Padding: core.Symmetric(2, 8), CornerRadius: 10},
					StyleFunc: func() core.Style {
						tk := adwTokens(cx)
						t := get()
						if t.Status == 6 || t.IsCompleted() {
							return core.Style{Background: tk.SuccessSoft, Color: tk.SuccessText}
						}
						return core.Style{Background: tk.AccentBg.Faded(0.16), Color: tk.AccentText}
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
							Style: adwTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold}),
						},
					},
				},
			),
			adwProgressBar(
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
						core.Style{Gap: 4, Padding: core.Edges{Left: 8, Top: 2}},
						core.Each(
							func() []bili.TaskCheckpointProgress { return get().CheckPoints },
							func(cp bili.TaskCheckpointProgress) string { return cp.SID },
							func(cx *core.Scope, cp func() bili.TaskCheckpointProgress, _ func() int) core.Node {
								return hStack(
									core.Style{Gap: 8, AlignItems: core.AlignCenter},
									core.Text{
										ContentFunc: func() string { return checkpointDisplayName(cp()) },
										Style:       adwTypeCaption.Merge(core.Style{FlexGrow: 1}),
										StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).DimLabel} },
									},
									core.Text{
										ContentFunc: func() string {
											c := cp()
											return locales.TaskCountLabel(cx, formatNum(c.CurValue), formatNum(c.LimitValue))
										},
										Style:     adwTypeCaption.Merge(core.Style{FontVariant: core.FontTabularNums}),
										StyleFunc: func() core.Style { return core.Style{Color: adwTokens(cx).DimLabel} },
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
										Style:     adwTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold}),
										StyleFunc: func() core.Style { return core.Style{Color: adwTokens(cx).AccentText} },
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

// adwDialog renders a GNOME / libadwaita AdwDialog (12pt radius, Adw fade+scale entrance, centered title).
func adwDialog(cx *core.Scope, open func() bool, onOpenChange func(bool, base.Reason), titleFunc, descFunc func() string, width core.Points, testID string, body []core.Node, footer []core.Node) core.Node {
	return base.Dialog{
		Open:         open,
		OnOpenChange: onOpenChange,
		LabelFunc:    titleFunc,
		TestID:       testID,
		BackdropStyle: core.Style{
			Background: core.RGBA(0x000000, 0.42),
			Transition: core.Transition{
				Properties: core.TransitionOpacity,
				Duration:   200 * time.Millisecond,
				Easing:     adwCurveEaseOut,
			},
		},
		BackdropStartingStyle: core.Style{Opacity: core.Alpha(0)},
		BackdropEndingStyle:   core.Style{Opacity: core.Alpha(0)},
		StartingStyle: core.Style{
			Opacity:   core.Alpha(0),
			Transform: core.Transform{Scale: 0.96},
		},
		EndingStyle: core.Style{
			Opacity:   core.Alpha(0),
			Transform: core.Transform{Scale: 0.96},
		},
		PopupStyle: core.Style{
			Width:        core.Pt(width),
			MaxWidth:     core.Pct(92),
			CornerRadius: 12,
			BorderWidth:  1,
			Padding:      core.All(22),
			Gap:          14,
			Shadows:      []core.BoxShadow{{Offset: core.Point{Y: 12}, Blur: 28, Color: core.RGBA(0x000000, 0.30)}},
			Transition: core.Transition{
				Properties: core.TransitionOpacity | core.TransitionTransform,
				Duration:   200 * time.Millisecond,
				Easing:     adwCurveEaseOut,
			},
		},
		PopupStyleFunc: func() core.Style {
			t := adwTokens(cx)
			return core.Style{Background: t.DialogBg, BorderColor: t.CardBorder, Color: t.WindowFg}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return titleFunc != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: titleFunc,
						Style:       adwTypeHeading.Merge(core.Style{FontSize: 17, TextAlign: core.TextAlignCenter}),
						StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).WindowFg} },
					}
				},
			},
			core.Show{
				When: func() bool { return descFunc != nil && descFunc() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: descFunc,
						Style:       adwTypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter}),
						StyleFunc:   func() core.Style { return core.Style{Color: adwTokens(cx).DimLabel} },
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
