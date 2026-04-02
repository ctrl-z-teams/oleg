package components

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func Badge(value int) fyne.CanvasObject {
	if value <= 0 {
		return widget.NewLabel("")
	}
	bg := canvas.NewCircle(color.NRGBA{R: 220, G: 38, B: 38, A: 255})
	label := widget.NewLabelWithStyle(fmt.Sprintf("%d", value), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	return container.NewGridWrap(fyne.NewSize(20, 20), container.NewStack(bg, container.NewCenter(label)))
}
