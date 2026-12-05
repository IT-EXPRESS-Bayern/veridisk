//go:build !nogui

package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// colorNameCard is the surface of panels, one step above the background.
const colorNameCard fyne.ThemeColorName = "veridiskCard"

// colorNameInfo marks neutral results such as benchmark figures.
const colorNameInfo fyne.ThemeColorName = "veridiskInfo"

type appTheme struct{}

func rgb(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 0xff} }

func (appTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	dark := v == theme.VariantDark
	pick := func(light, darkC color.NRGBA) color.Color {
		if dark {
			return darkC
		}
		return light
	}
	switch n {
	case theme.ColorNamePrimary, theme.ColorNameSuccess, theme.ColorNameFocus, theme.ColorNameHyperlink:
		return pick(rgb(22, 163, 74), rgb(34, 197, 94))
	case colorNameInfo:
		return pick(rgb(37, 99, 235), rgb(96, 165, 250))
	case theme.ColorNameWarning:
		return pick(rgb(217, 119, 6), rgb(245, 158, 11))
	case theme.ColorNameError:
		return pick(rgb(220, 38, 38), rgb(248, 113, 113))
	case theme.ColorNameBackground:
		return pick(rgb(243, 245, 247), rgb(17, 20, 24))
	case colorNameCard, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return pick(rgb(255, 255, 255), rgb(29, 33, 39))
	case theme.ColorNameInputBackground:
		return pick(rgb(248, 249, 250), rgb(36, 41, 48))
	case theme.ColorNameButton:
		return pick(rgb(233, 236, 240), rgb(44, 50, 58))
	case theme.ColorNameDisabledButton:
		return pick(rgb(229, 231, 235), rgb(38, 43, 50))
	case theme.ColorNameDisabled:
		return pick(rgb(156, 163, 175), rgb(98, 105, 115))
	case theme.ColorNameSeparator, theme.ColorNameInputBorder:
		return pick(rgb(226, 229, 234), rgb(48, 54, 62))
	case theme.ColorNameSelection:
		return color.NRGBA{R: 34, G: 197, B: 94, A: 0x40}
	case theme.ColorNameForeground:
		return pick(rgb(24, 28, 33), rgb(232, 235, 239))
	case theme.ColorNamePlaceHolder:
		return pick(rgb(107, 114, 128), rgb(148, 155, 165))
	}
	return theme.DefaultTheme().Color(n, v)
}

func (appTheme) Font(s fyne.TextStyle) fyne.Resource { return theme.DefaultTheme().Font(s) }

func (appTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }

func (appTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameInputRadius:
		return 8
	case theme.SizeNameSelectionRadius:
		return 8
	case theme.SizeNameHeadingText:
		return 22
	case theme.SizeNameSubHeadingText:
		return 17
	}
	return theme.DefaultTheme().Size(n)
}

// themeColor resolves a color name against the current theme and variant.
func themeColor(n fyne.ThemeColorName) color.Color {
	s := fyne.CurrentApp().Settings()
	return s.Theme().Color(n, s.ThemeVariant())
}

// tinted returns c with alpha a, for soft backgrounds of status colors.
func tinted(c color.Color, a uint8) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: a}
}
