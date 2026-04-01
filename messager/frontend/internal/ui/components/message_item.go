package components

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/domain"
)

var messageMetaColor = color.NRGBA{R: 110, G: 110, B: 110, A: 255}

type MessageItemRefs struct {
	Sender       *canvas.Text
	Body         *widget.Label
	Time         *canvas.Text
	StatusRow    *fyne.Container
	CheckerText  *canvas.Text
	DeliveryText *canvas.Text
	Legend       *canvas.Text
}

func NewMessageItemTemplate() fyne.CanvasObject {
	sender := canvas.NewText("", color.NRGBA{R: 30, G: 30, B: 30, A: 255})
	sender.TextStyle = fyne.TextStyle{Bold: true}
	sender.TextSize = 15

	body := widget.NewLabel("")
	body.Wrapping = fyne.TextWrapWord

	timeText := canvas.NewText("", messageMetaColor)
	timeText.TextSize = 11

	checkerText := canvas.NewText("", ColorNeutral)
	checkerText.TextStyle = fyne.TextStyle{Bold: true}
	checkerText.TextSize = 11
	deliveryText := canvas.NewText("", ColorNeutral)
	deliveryText.TextStyle = fyne.TextStyle{Bold: true}
	deliveryText.TextSize = 11
	legend := canvas.NewText("", messageMetaColor)
	legend.TextSize = 11

	statusRow := container.NewHBox(
		timeText,
		layout.NewSpacer(),
		canvas.NewText("checker", messageMetaColor), checkerText,
		widget.NewSeparator(),
		canvas.NewText("delivery", messageMetaColor), deliveryText,
	)

	content := container.NewVBox(sender, body, statusRow, legend)
	return container.NewPadded(content)
}

func BindMessageItem(obj fyne.CanvasObject, msg domain.Message) {
	outer := obj.(*fyne.Container)
	content := outer.Objects[0].(*fyne.Container)

	sender := content.Objects[0].(*canvas.Text)
	body := content.Objects[1].(*widget.Label)
	statusRow := content.Objects[2].(*fyne.Container)
	legend := content.Objects[3].(*canvas.Text)

	timeText := statusRow.Objects[0].(*canvas.Text)
	checkerText := statusRow.Objects[3].(*canvas.Text)
	deliveryText := statusRow.Objects[6].(*canvas.Text)

	if msg.IsOutgoing {
		sender.Text = "You"
	} else {
		sender.Text = msg.SenderName
	}
	body.SetText(msg.Text)
	timeText.Text = msg.CreatedAt.Format("15:04")

	checkerSymbol, checkerColor := CheckerVisual(msg.CheckerStatus)
	checkerText.Text = checkerSymbol
	checkerText.Color = checkerColor

	deliverySymbol, deliveryColor := DeliveryVisual(msg.DeliveryStatus)
	deliveryText.Text = deliverySymbol
	deliveryText.Color = deliveryColor

	if msg.IsOutgoing {
		statusRow.Show()
		legend.Text = StatusLegend(msg)
		legend.Show()
	} else {
		statusRow.Hide()
		legend.Hide()
	}

	sender.Refresh()
	timeText.Refresh()
	checkerText.Refresh()
	deliveryText.Refresh()
	legend.Refresh()
}
