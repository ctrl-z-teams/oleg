package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/domain"
)

func NewMessageItemTemplate() fyne.CanvasObject {
	avatarHost := container.NewMax()
	avatarSlot := container.NewGridWrap(fyne.NewSize(28, 28), avatarHost)

	sender := canvas.NewText("", SenderPeerColor)
	sender.TextStyle = fyne.TextStyle{Bold: true}
	sender.TextSize = 15

	body := widget.NewLabel("")
	body.Wrapping = fyne.TextWrapWord

	timeText := canvas.NewText("", MessageMetaColor)
	timeText.TextSize = 11

	checkerText := canvas.NewText("", ColorNeutral)
	checkerText.TextStyle = fyne.TextStyle{Bold: true}
	checkerText.TextSize = 11
	deliveryText := canvas.NewText("", ColorNeutral)
	deliveryText.TextStyle = fyne.TextStyle{Bold: true}
	deliveryText.TextSize = 11
	legend := canvas.NewText("", MessageMetaColor)
	legend.TextSize = 11

	statusRow := container.NewHBox(
		timeText,
		layout.NewSpacer(),
		canvas.NewText("checker", MessageMetaColor), checkerText,
		widget.NewSeparator(),
		canvas.NewText("delivery", MessageMetaColor), deliveryText,
	)

	content := container.NewVBox(sender, body, statusRow, legend)
	row := container.NewHBox(avatarSlot, container.NewPadded(content))
	return row
}

func BindMessageItem(obj fyne.CanvasObject, msg domain.Message, incomingUser domain.User) {
	row := obj.(*fyne.Container)
	avatarSlot := row.Objects[0].(*fyne.Container)
	avatarHost := avatarSlot.Objects[0].(*fyne.Container)
	contentPad := row.Objects[1].(*fyne.Container)
	content := contentPad.Objects[0].(*fyne.Container)

	sender := content.Objects[0].(*canvas.Text)
	body := content.Objects[1].(*widget.Label)
	statusRow := content.Objects[2].(*fyne.Container)
	legend := content.Objects[3].(*canvas.Text)

	timeText := statusRow.Objects[0].(*canvas.Text)
	checkerText := statusRow.Objects[3].(*canvas.Text)
	deliveryText := statusRow.Objects[6].(*canvas.Text)

	if msg.IsOutgoing {
		sender.Text = "You"
		sender.Color = SenderYouColor
		avatarHost.Objects = nil
	} else {
		sender.Text = msg.SenderName
		sender.Color = SenderPeerColor
		avatarHost.Objects = []fyne.CanvasObject{NewAvatar(incomingUser, 28).View()}
	}
	avatarHost.Refresh()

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
