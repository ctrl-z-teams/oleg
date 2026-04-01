package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func HeaderBar(title, subtitle string, onLogout func()) fyne.CanvasObject {
	logout := widget.NewButton("Logout", onLogout)
	return container.NewBorder(nil, widget.NewSeparator(), nil, logout, container.NewVBox(widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), widget.NewLabel(subtitle)))
}
