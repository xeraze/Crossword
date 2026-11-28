package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type DarkCrosswordTheme struct{}

func (t *DarkCrosswordTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.RGBA{24, 27, 32, 255}
	case theme.ColorNameForeground:
		return color.RGBA{225, 230, 238, 255}
	case theme.ColorNameButton:
		return color.RGBA{45, 105, 165, 255}
	case theme.ColorNameDisabledButton:
		return color.RGBA{65, 70, 78, 255}
	case theme.ColorNameHover:
		return color.RGBA{255, 255, 255, 12}
	case theme.ColorNamePrimary:
		return color.RGBA{75, 145, 215, 255}
	case theme.ColorNameFocus:
		return color.RGBA{75, 145, 215, 100}
	case theme.ColorNamePlaceHolder:
		return color.RGBA{135, 145, 158, 255}
	case theme.ColorNameSeparator:
		return color.RGBA{55, 62, 72, 255}
	case theme.ColorNameInputBackground:
		return color.RGBA{35, 40, 48, 255}
	case theme.ColorNameOverlayBackground:
		return color.RGBA{29, 33, 40, 255}
	case theme.ColorNameHeaderBackground:
		return color.RGBA{29, 33, 40, 255}
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (t *DarkCrosswordTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *DarkCrosswordTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *DarkCrosswordTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
