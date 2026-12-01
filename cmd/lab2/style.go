package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var palette = struct {
	background, glow, panel, field, question, border color.NRGBA
	ink, muted, accent, accentInk, accentSurface     color.NRGBA
	disabled, success                                color.NRGBA
}{
	background:    rgb(0x13121C),
	glow:          rgb(0x3B2257),
	panel:         rgb(0x201F2C),
	field:         rgb(0x2A2838),
	question:      rgb(0x302E3E),
	border:        rgb(0x615675),
	ink:           rgb(0xF5F2FC),
	muted:         rgb(0xC2B8CE),
	accent:        rgb(0xC18AFF),
	accentInk:     rgb(0x211331),
	accentSurface: rgb(0x392B4B),
	disabled:      rgb(0x3A354A),
	success:       rgb(0xA1E7B6),
}

func rgb(hex uint32) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

type graphiteTheme struct{}

var _ fyne.Theme = (*graphiteTheme)(nil)

func (*graphiteTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return palette.background
	case theme.ColorNameOverlayBackground:
		return palette.panel
	case theme.ColorNameForeground:
		return palette.ink
	case theme.ColorNamePrimary:
		return palette.accent
	case theme.ColorNameForegroundOnPrimary:
		return palette.accentInk
	case theme.ColorNameInputBackground:
		return palette.field
	case theme.ColorNameButton, theme.ColorNameDisabledButton:
		return palette.disabled
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return palette.border
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return palette.muted
	case theme.ColorNameFocus:
		return palette.accent
	case theme.ColorNameSuccess:
		return palette.success
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (*graphiteTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (*graphiteTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (*graphiteTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 17
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameInputRadius:
		return 8
	default:
		return theme.DefaultTheme().Size(name)
	}
}
