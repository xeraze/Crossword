package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type LightCrosswordTheme struct{}

func (t *LightCrosswordTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if variant == theme.VariantDark {
		variant = theme.VariantLight
	}
	switch name {
	case theme.ColorNameBackground:
		return color.RGBA{240, 242, 245, 255}
	case theme.ColorNameButton:
		return color.RGBA{0, 120, 215, 255}
	case theme.ColorNameForeground:
		return color.RGBA{30, 30, 35, 255}
	case theme.ColorNameDisabledButton:
		return color.RGBA{200, 200, 200, 255}
	case theme.ColorNameHover:
		return color.RGBA{0, 120, 215, 30}
	case theme.ColorNamePlaceHolder:
		return color.RGBA{160, 160, 160, 255}
	case theme.ColorNamePrimary:
		return color.RGBA{0, 120, 215, 255}
	case theme.ColorNameSeparator:
		return color.RGBA{200, 200, 205, 255}
	case theme.ColorNameInputBackground:
		return color.White
	case theme.ColorNameOverlayBackground:
		return color.White
	case theme.ColorNameHeaderBackground:
		return color.RGBA{235, 237, 240, 255}
	default:
		return theme.DefaultTheme().Color(name, theme.VariantLight)
	}
}

func (t *LightCrosswordTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *LightCrosswordTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *LightCrosswordTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
