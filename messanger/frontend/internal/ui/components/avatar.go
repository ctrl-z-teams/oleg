package components

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func Avatar(initials string, size float32) fyne.CanvasObject {
	circle := canvas.NewCircle(color.NRGBA{R: 37, G: 99, B: 235, A: 255})
	label := widget.NewLabelWithStyle(initials, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	return container.NewGridWrap(fyne.NewSize(size, size), container.NewStack(circle, container.NewCenter(label)))
}
