package screens

import (
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/state"
	"messager/frontend/internal/ui/components"
)

type MessengerScreen struct {
	controller *state.Controller
	state      state.ViewState

	chatSearch    *widget.Entry
	chatList      *widget.List
	chatTitle     *widget.Label
	chatSubtitle  *widget.Label
	messageList   *widget.List
	emptyState    *fyne.Container
	messageInput  *widget.Entry
	errorLabel    *widget.Label
	messageHolder *fyne.Container
}

func NewMessengerScreen(controller *state.Controller) *MessengerScreen {
	return &MessengerScreen{controller: controller, state: controller.Snapshot()}
}

func (s *MessengerScreen) Build() fyne.CanvasObject {
	s.controller.SetOnChange(func(next state.ViewState) {
		fyne.Do(func() {
			s.state = next
			s.refresh()
		})
	})

	left := s.buildChatSidebar()
	right := s.buildConversationPanel()

	split := container.NewHSplit(left, right)
	split.SetOffset(0.28)
	s.refresh()
	return split
}

func (s *MessengerScreen) buildChatSidebar() fyne.CanvasObject {
	s.chatSearch = widget.NewEntry()
	s.chatSearch.SetPlaceHolder("Search chats")
	s.chatSearch.OnChanged = s.controller.SetFilter

	s.chatList = widget.NewList(
		func() int { return len(s.state.FilteredChats) },
		func() fyne.CanvasObject {
			title := widget.NewLabel("chat")
			title.TextStyle = fyne.TextStyle{Bold: true}
			subtitle := widget.NewLabel("subtitle")
			subtitle.Truncation = fyne.TextTruncateEllipsis
			return container.NewVBox(title, subtitle)
		},
		func(i widget.ListItemID, obj fyne.CanvasObject) {
			if i < 0 || i >= len(s.state.FilteredChats) {
				return
			}
			chat := s.state.FilteredChats[i]
			box := obj.(*fyne.Container)
			box.Objects[0].(*widget.Label).SetText(chat.Title)
			box.Objects[1].(*widget.Label).SetText(chat.Subtitle)
		},
	)
	s.chatList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(s.state.FilteredChats) {
			return
		}
		_ = s.controller.SelectChat(context.Background(), s.state.FilteredChats[id].ID)
	}

	profile := container.NewHBox(widget.NewIcon(theme.AccountIcon()), widget.NewLabelWithStyle("You", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	return container.NewBorder(container.NewVBox(profile, s.chatSearch), nil, nil, nil, s.chatList)
}

func (s *MessengerScreen) buildConversationPanel() fyne.CanvasObject {
	s.chatTitle = widget.NewLabelWithStyle("Select a chat", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	s.chatSubtitle = widget.NewLabel("No conversation selected")
	header := container.NewVBox(s.chatTitle, s.chatSubtitle)

	s.messageList = widget.NewList(
		func() int { return len(s.state.Messages) },
		func() fyne.CanvasObject {
			sender := widget.NewLabel("")
			body := widget.NewLabel("")
			body.Wrapping = fyne.TextWrapWord
			meta := widget.NewLabel("")
			checkerText := canvas.NewText("", components.ColorNeutral)
			checkerText.TextStyle = fyne.TextStyle{Bold: true}
			deliveryText := canvas.NewText("", components.ColorNeutral)
			deliveryText.TextStyle = fyne.TextStyle{Bold: true}
			statusLegend := widget.NewLabel("")
			status := container.NewHBox(
				widget.NewLabel("checker"), checkerText,
				layout.NewSpacer(),
				widget.NewLabel("delivery"), deliveryText,
			)
			return container.NewVBox(sender, body, meta, status, statusLegend)
		},
		func(i widget.ListItemID, obj fyne.CanvasObject) {
			if i < 0 || i >= len(s.state.Messages) {
				return
			}
			msg := s.state.Messages[i]
			box := obj.(*fyne.Container)
			sender := box.Objects[0].(*widget.Label)
			body := box.Objects[1].(*widget.Label)
			meta := box.Objects[2].(*widget.Label)
			status := box.Objects[3].(*fyne.Container)
			checkerText := status.Objects[1].(*canvas.Text)
			deliveryText := status.Objects[4].(*canvas.Text)
			statusLegend := box.Objects[4].(*widget.Label)

			if msg.IsOutgoing {
				sender.SetText("You")
			} else {
				sender.SetText(msg.SenderName)
			}
			body.SetText(msg.Text)
			meta.SetText(msg.CreatedAt.Format("15:04"))

			checkerSymbol, checkerColor := components.CheckerVisual(msg.CheckerStatus)
			checkerText.Text = checkerSymbol
			checkerText.Color = checkerColor
			checkerText.Refresh()

			deliverySymbol, deliveryColor := components.DeliveryVisual(msg.DeliveryStatus)
			deliveryText.Text = deliverySymbol
			deliveryText.Color = deliveryColor
			deliveryText.Refresh()

			if msg.IsOutgoing {
				status.Show()
				statusLegend.SetText(components.StatusLegend(msg))
			} else {
				status.Hide()
				statusLegend.SetText("")
			}
		},
	)

	s.emptyState = container.NewCenter(widget.NewLabel("Select a chat to start messaging"))
	s.messageHolder = container.NewMax(s.emptyState)

	s.errorLabel = widget.NewLabel("")
	s.errorLabel.Importance = widget.DangerImportance
	s.messageInput = widget.NewMultiLineEntry()
	s.messageInput.SetMinRowsVisible(3)
	s.messageInput.SetPlaceHolder("Type a message")

	send := widget.NewButtonWithIcon("Send", theme.MailSendIcon(), func() {
		if err := s.controller.SendMessage(context.Background(), s.messageInput.Text); err == nil {
			s.messageInput.SetText("")
		}
	})

	composer := container.NewBorder(s.errorLabel, nil, nil, send, s.messageInput)
	return container.NewBorder(header, composer, nil, nil, s.messageHolder)
}

func (s *MessengerScreen) refresh() {
	s.chatList.Refresh()
	selected := s.currentChatTitle()
	if selected == "" {
		s.chatTitle.SetText("Select a chat")
		s.chatSubtitle.SetText("No conversation selected")
		s.messageHolder.Objects = []fyne.CanvasObject{s.emptyState}
		s.messageHolder.Refresh()
	} else {
		s.chatTitle.SetText(selected)
		s.chatSubtitle.SetText(fmt.Sprintf("%d messages", len(s.state.Messages)))
		s.messageHolder.Objects = []fyne.CanvasObject{container.NewVScroll(s.messageList)}
		s.messageHolder.Refresh()
		s.messageList.Refresh()
	}

	if s.state.Error != "" {
		s.errorLabel.SetText(s.state.Error)
	} else {
		s.errorLabel.SetText("")
	}
}

func (s *MessengerScreen) currentChatTitle() string {
	for _, chat := range s.state.Chats {
		if chat.ID == s.state.SelectedChatID {
			return chat.Title
		}
	}
	return ""
}
