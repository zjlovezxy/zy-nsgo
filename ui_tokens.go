package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	appearanceDark   = "dark"
	appearanceLight  = "light"
	appearanceSystem = "system"
)

// Package-level curated themes (never allocated per frame).
var (
	themeDark = &ui.Theme{
		Dark:           true,
		Background:     s.Hex("#0B0C0F"),
		Surface:        s.Hex("#14161D"),
		SurfaceHover:   s.Hex("#1E212C"),
		SurfacePressed: s.Hex("#262A38"),
		Border:         s.Hex("#242834"),
		BorderStrong:   s.Hex("#363B4D"),
		Text:           s.Hex("#F3F4F6"),
		TextMuted:      s.Hex("#8E95A5"),
		Accent:         s.Hex("#E86F3A"),
		AccentHover:    s.Hex("#F0804E"),
		AccentPressed:  s.Hex("#CF5D2C"),
		AccentText:     s.Hex("#FFFFFF"),
		Danger:         s.Hex("#EF4444"),
		Success:        s.Hex("#10B981"),
		Warning:        s.Hex("#F59E0B"),
		Selection:      s.RGBA(232, 111, 58, 0.24),
		Focus:          s.RGBA(232, 111, 58, 0.72),
		Scrollbar:      s.RGBA(255, 255, 255, 0.22),
		ScrollbarWidth: 6,
		Radius:         10,
		FontSize:       13.5,
		Spacing:        4,
	}

	themeLight = &ui.Theme{
		Dark:           false,
		Background:     s.Hex("#F6F5F2"),
		Surface:        s.Hex("#FFFFFF"),
		SurfaceHover:   s.Hex("#EFECE6"),
		SurfacePressed: s.Hex("#E5E1DA"),
		Border:         s.Hex("#E2DFD8"),
		BorderStrong:   s.Hex("#CFCAC0"),
		Text:           s.Hex("#18181B"),
		TextMuted:      s.Hex("#71717A"),
		Accent:         s.Hex("#D65122"),
		AccentHover:    s.Hex("#BE451B"),
		AccentPressed:  s.Hex("#A33915"),
		AccentText:     s.Hex("#FFFFFF"),
		Danger:         s.Hex("#DC2626"),
		Success:        s.Hex("#059669"),
		Warning:        s.Hex("#D97706"),
		Selection:      s.RGBA(214, 81, 34, 0.18),
		Focus:          s.RGBA(214, 81, 34, 0.55),
		Scrollbar:      s.RGBA(0, 0, 0, 0.22),
		ScrollbarWidth: 6,
		Radius:         10,
		FontSize:       13.5,
		Spacing:        4,
	}
)

// Adaptive semantic design tokens across Light & Dark themes.
var (
	colSidebarBg   = s.LightDark(s.Hex("#EFEDE8"), s.Hex("#101218"))
	colInsetBg     = s.LightDark(s.Hex("#EAE7E0"), s.Hex("#181B24"))
	colElevatedBg  = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1D202B"))
	colLine        = s.LightDark(s.RGBA(24, 24, 27, 0.10), s.RGBA(255, 255, 255, 0.08))
	colFaint       = s.LightDark(s.RGBA(24, 24, 27, 0.36), s.RGBA(243, 244, 246, 0.34))
	colAccentSoft  = s.LightDark(s.RGBA(214, 81, 34, 0.12), s.RGBA(232, 111, 58, 0.16))
	colSuccessSoft = s.LightDark(s.RGBA(5, 150, 105, 0.12), s.RGBA(16, 185, 129, 0.16))
	colDangerSoft  = s.LightDark(s.RGBA(220, 38, 38, 0.12), s.RGBA(239, 68, 68, 0.16))
	colWarningSoft = s.LightDark(s.RGBA(217, 119, 6, 0.12), s.RGBA(245, 158, 11, 0.16))
	colGlassDark   = s.RGBA(10, 11, 15, 0.76)
	colWhite       = s.Hex("#FFFFFF")
)

// Shared package-level gradients & shadows.
var (
	gradBrand = ui.LinearGradient{
		From:  s.Hex("#6366F1"),
		To:    s.Hex("#E86F3A"),
		Angle: 135,
		Oklab: true,
	}
	gradPosterVignette = ui.LinearGradient{
		From:  s.RGBA(0, 0, 0, 0.0),
		To:    s.RGBA(0, 0, 0, 0.86),
		Angle: 180,
		Start: 0.42,
		End:   1.0,
	}
	gradPosterFallback = ui.LinearGradient{
		From:  s.Hex("#1E2232"),
		To:    s.Hex("#11131C"),
		Angle: 150,
		Oklab: true,
	}
	shadowCard = []s.BoxShadow{
		{Y: 2, Blur: 10, Color: s.RGBA(0, 0, 0, 0.14)},
	}
	shadowCardHover = []s.BoxShadow{
		{Y: 8, Blur: 22, Color: s.RGBA(0, 0, 0, 0.30)},
	}
)

type btnVariant uint8

const (
	btnDefault btnVariant = iota
	btnPrimary
	btnOutline
	btnGhost
	btnSubtle
	btnDanger
)

func btnStyleFor(v btnVariant) s.Attr {
	switch v {
	case btnPrimary:
		return s.Of(
			s.Background(s.Palette.Accent),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Accent),
			s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover)),
		)
	case btnOutline:
		return s.Of(
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.BorderStrong)),
		)
	case btnGhost:
		return s.Of(
			s.Background(s.Transparent),
			s.BorderWidth(1),
			s.BorderColor(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		)
	case btnSubtle:
		return s.Of(
			s.Background(colAccentSoft),
			s.BorderWidth(1),
			s.BorderColor(s.Transparent),
			s.Hover(s.Background(colAccentSoft)),
		)
	case btnDanger:
		return s.Of(
			s.Background(colDangerSoft),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Danger),
			s.Hover(s.Background(colDangerSoft)),
		)
	default:
		return s.Of(
			s.Background(colInsetBg),
			s.BorderWidth(1),
			s.BorderColor(colLine),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		)
	}
}

func btnTextColorFor(v btnVariant) s.Color {
	switch v {
	case btnPrimary:
		return s.Palette.AccentText
	case btnSubtle:
		return s.Palette.Accent
	case btnDanger:
		return s.Palette.Danger
	default:
		return s.Palette.Text
	}
}

func lobeBtn(icon *ui.SVG, label string, variant btnVariant, onClick func()) ui.Element {
	fg := btnTextColorFor(variant)
	return ui.ButtonBase().Label(label).OnClick(onClick).Style(
		s.Padding(6, 12),
		s.Gap(6),
		s.Radius(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		btnStyleFor(variant),
	).Children(func() {
		if icon != nil {
			svgIcon(icon, 14, fg)
		}
		if label != "" {
			ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(fg), s.NoWrap(true))
		}
	})
}

func lobeBtnDyn(icon *ui.SVG, labelFn func() string, variantFn func() btnVariant, onClick func()) ui.Element {
	return ui.ButtonBase().Label(labelFn).OnClick(onClick).Style(
		s.Padding(6, 12),
		s.Gap(6),
		s.Radius(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			return btnStyleFor(variantFn())
		}),
	).Children(func() {
		if icon != nil {
			svgIcon(icon, 14, s.Palette.Text).Style(s.Dynamic(func() s.Attr {
				return s.TextColor(btnTextColorFor(variantFn()))
			}))
		}
		ui.Text(labelFn).Style(
			s.FontSize(12.5),
			s.FontWeight(s.Medium),
			s.NoWrap(true),
			s.Dynamic(func() s.Attr {
				return s.TextColor(btnTextColorFor(variantFn()))
			}),
		)
	})
}

func lobeIconBtn(icon *ui.SVG, label string, size float32, active bool, onClick func()) ui.Element {
	bg := s.Color(s.Transparent)
	fg := s.Palette.TextMuted
	if active {
		bg = colAccentSoft
		fg = s.Palette.Accent
	}
	return ui.ButtonBase().Label(label).Tooltip(label).OnClick(onClick).Style(
		s.Width(size),
		s.Height(size),
		s.Radius(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		svgIcon(icon, 15, fg)
	})
}

func lobePill(label string, active bool, onClick func()) ui.Element {
	bg := colInsetBg
	bd := colLine
	fg := s.Palette.TextMuted
	hover := s.Palette.SurfaceHover
	if active {
		bg = s.Palette.Accent
		bd = s.Palette.Accent
		fg = s.Palette.AccentText
		hover = s.Palette.AccentHover
	}
	return ui.ButtonBase().Label(label).OnClick(onClick).Style(
		s.Padding(5, 11),
		s.Radius(999),
		s.BorderWidth(1),
		s.BorderColor(bd),
		s.Background(bg),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(hover)),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(fg), s.NoWrap(true))
	})
}

type tagVariant uint8

const (
	tagNeutral tagVariant = iota
	tagAccent
	tagSuccess
	tagDanger
	tagWarning
	tagOutline
	tagGlass
)

func lobeTag(text string, variant tagVariant) ui.Element {
	bg := colInsetBg
	bd := colLine
	fg := s.Palette.TextMuted
	switch variant {
	case tagAccent:
		bg = colAccentSoft
		bd = s.Transparent
		fg = s.Palette.Accent
	case tagSuccess:
		bg = colSuccessSoft
		bd = s.Transparent
		fg = s.Palette.Success
	case tagDanger:
		bg = colDangerSoft
		bd = s.Transparent
		fg = s.Palette.Danger
	case tagWarning:
		bg = colWarningSoft
		bd = s.Transparent
		fg = s.Palette.Warning
	case tagOutline:
		bg = s.Transparent
		bd = s.Palette.Border
		fg = s.Palette.TextMuted
	case tagGlass:
		bg = colGlassDark
		bd = s.RGBA(255, 255, 255, 0.14)
		fg = colWhite
	}
	return ui.Row().Style(
		s.Padding(2, 7),
		s.Radius(6),
		s.BorderWidth(1),
		s.BorderColor(bd),
		s.Background(bg),
		s.Align(s.Center),
	).Children(func() {
		ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(fg), s.NoWrap(true), s.MaxLines(1), s.Ellipsis("…"))
	})
}

func lobePageHeader(title string, subtitle func() string, trailing func()) {
	ui.Row().DragWindow().Style(
		s.Width(s.Fill),
		s.Padding(16, 24),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(14),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colLine),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
			if subtitle != nil {
				ui.Text(subtitle).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			}
		})
		if trailing != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(trailing)
		}
	})
}

func lobeEmptyState(icon *ui.SVG, title, desc string, action func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(48, 24),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(12),
		s.Radius(14),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(colLine),
	).Children(func() {
		ui.Box().Style(
			s.Width(48),
			s.Height(48),
			s.Radius(12),
			s.Background(colInsetBg),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(func() {
			svgIcon(icon, 22, s.Palette.TextMuted)
		})
		ui.Text(title).Style(s.FontSize(15.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		if desc != "" {
			ui.Text(desc).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.MaxWidth(420), s.TextAlign(s.Center))
		}
		if action != nil {
			ui.Box().Style(s.Height(4))
			action()
		}
	})
}

func lobeSectionCard(icon *ui.SVG, title, subtitle string, trailing func(), body func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(18),
		s.Gap(14),
		s.Radius(12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(colLine),
		s.Shadow(shadowCard),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Grow(1), s.MinWidth(0)).Children(func() {
				if icon != nil {
					ui.Box().Style(
						s.Width(32),
						s.Height(32),
						s.Radius(8),
						s.Background(colInsetBg),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						svgIcon(icon, 16, s.Palette.Accent)
					})
				}
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(title).Style(s.FontSize(14.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					if subtitle != "" {
						ui.Text(subtitle).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					}
				})
			})
			if trailing != nil {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(trailing)
			}
		})
		body()
	})
}
