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
	leftSpacer := layout.NewSpacer()
	rightSpacer := layout.NewSpacer()

	avatarHost := container.NewMax()
	avatarSlot := container.NewGridWrap(fyne.NewSize(AvatarSizeSmall, AvatarSizeSmall), avatarHost)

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

	bubbleContent := container.NewVBox(sender, body, statusRow, legend)
	bubble := widget.NewCard("", "", container.NewPadded(bubbleContent))
	bubble.SetContent(container.NewPadded(bubbleContent))

	row := container.NewHBox(leftSpacer, avatarSlot, bubble, rightSpacer)
	return container.NewPadded(row)
}

func BindMessageItem(obj fyne.CanvasObject, msg domain.Message, incomingUser domain.User) {
	outer := obj.(*fyne.Container)
	row := outer.Objects[0].(*fyne.Container)

	leftSpacer := row.Objects[0]
	avatarSlot := row.Objects[1].(*fyne.Container)
	bubble := row.Objects[2].(*widget.Card)
	rightSpacer := row.Objects[3]

	avatarHost := avatarSlot.Objects[0].(*fyne.Container)
	bubblePadding := bubble.Content.(*fyne.Container)
	bubbleContent := bubblePadding.Objects[0].(*fyne.Container)

	sender := bubbleContent.Objects[0].(*canvas.Text)
	body := bubbleContent.Objects[1].(*widget.Label)
	statusRow := bubbleContent.Objects[2].(*fyne.Container)
	legend := bubbleContent.Objects[3].(*canvas.Text)

	timeText := statusRow.Objects[0].(*canvas.Text)
	checkerText := statusRow.Objects[3].(*canvas.Text)
	deliveryText := statusRow.Objects[6].(*canvas.Text)

	if msg.IsOutgoing {
		sender.Text = "You"
		sender.Color = SenderYouColor
		avatarSlot.Hide()
		avatarHost.Objects = nil
		leftSpacer.Show()
		rightSpacer.Hide()
	} else {
		sender.Text = msg.SenderName
		sender.Color = SenderPeerColor
		avatarSlot.Show()
		avatarHost.Objects = []fyne.CanvasObject{NewAvatar(incomingUser, AvatarSizeSmall).View()}
		leftSpacer.Hide()
		rightSpacer.Show()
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
