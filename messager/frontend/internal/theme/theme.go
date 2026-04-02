package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type MessengerTheme struct{}

func (MessengerTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNamePrimary {
		return color.NRGBA{R: 44, G: 123, B: 229, A: 255}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (MessengerTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}
func (MessengerTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}
func (MessengerTheme) Size(name fyne.ThemeSizeName) float32 { return theme.DefaultTheme().Size(name) }
