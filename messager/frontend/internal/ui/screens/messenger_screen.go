package screens

import (
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/state"
	"messager/frontend/internal/ui/components"
)

type MessengerScreen struct {
	controller *state.Controller
	onLogout   func()
	state      state.ViewState

	chatSearch    *widget.Entry
	chatList      *widget.List
	chatTitle     *widget.Label
	chatSubtitle  *widget.Label
	headerAvatar  *fyne.Container
	messageList   *widget.List
	emptyState    *fyne.Container
	messageInput  *widget.Entry
	errorLabel    *widget.Label
	messageHolder *fyne.Container
	userInfoHost  *fyne.Container
	rightSplit    *container.Split
}

func NewMessengerScreen(controller *state.Controller, onLogout func()) *MessengerScreen {
	return &MessengerScreen{controller: controller, onLogout: onLogout, state: controller.Snapshot()}
}

func (s *MessengerScreen) Build() fyne.CanvasObject {
	s.controller.SetOnChange(func(next state.ViewState) {
		fyne.Do(func() {
			s.state = next
			s.refresh()
		})
	})

	left := s.buildChatSidebar()
	right := s.buildConversationArea()

	split := container.NewHSplit(left, right)
	split.SetOffset(0.30)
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
			avatarHost := container.NewMax()
			title := widget.NewLabel("chat")
			title.TextStyle = fyne.TextStyle{Bold: true}
			title.Truncation = fyne.TextTruncateEllipsis
			subtitle := widget.NewLabel("subtitle")
			subtitle.Truncation = fyne.TextTruncateEllipsis
			texts := container.NewVBox(title, subtitle)
			return container.NewBorder(nil, nil, avatarHost, nil, texts)
		},
		func(i widget.ListItemID, obj fyne.CanvasObject) {
			if i < 0 || i >= len(s.state.FilteredChats) {
				return
			}
			chat := s.state.FilteredChats[i]
			row := obj.(*fyne.Container)
			var avatarHost *fyne.Container
			var texts *fyne.Container
			for _, child := range row.Objects {
				c, ok := child.(*fyne.Container)
				if !ok {
					continue
				}
				if len(c.Objects) == 0 && avatarHost == nil {
					avatarHost = c
					continue
				}
				if len(c.Objects) >= 2 && texts == nil {
					if _, ok := c.Objects[0].(*widget.Label); ok {
						texts = c
					}
				}
			}
			if avatarHost == nil || texts == nil {
				return
			}

			avatarHost.Objects = []fyne.CanvasObject{components.NewAvatar(chat.PrimaryUser, components.AvatarSizeChat).View()}
			avatarHost.Refresh()
			texts.Objects[0].(*widget.Label).SetText(chat.Title)
			texts.Objects[1].(*widget.Label).SetText(chat.Subtitle)
		},
	)
	s.chatList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(s.state.FilteredChats) {
			return
		}
		_ = s.controller.SelectChat(context.Background(), s.state.FilteredChats[id].ID)
	}

	profileAvatar := components.NewAvatar(s.state.SelectedUser, components.AvatarSizeSmall).View()
	profile := container.NewHBox(profileAvatar, widget.NewLabelWithStyle("You", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	logoutBtn := widget.NewButton("Log out", func() {
		if s.onLogout != nil {
			s.onLogout()
		}
	})
	logoutBtn.Importance = widget.LowImportance

	top := container.NewBorder(nil, nil, nil, logoutBtn, profile)
	return container.NewBorder(container.NewVBox(top, s.chatSearch), nil, nil, nil, container.NewPadded(s.chatList))
}

func (s *MessengerScreen) buildConversationArea() fyne.CanvasObject {
	s.chatTitle = widget.NewLabelWithStyle("Select a chat", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	s.chatSubtitle = widget.NewLabel("No conversation selected")
	s.headerAvatar = container.NewMax(components.NewAvatar(s.state.SelectedUser, components.AvatarSizeSmall).View())

	userInfoBtn := widget.NewButtonWithIcon("", theme.InfoIcon(), func() {
		s.controller.ToggleUserInfoPanel()
	})
	userInfoBtn.Importance = widget.LowImportance

	headerText := container.NewVBox(s.chatTitle, s.chatSubtitle)
	header := container.NewBorder(nil, nil, container.NewHBox(s.headerAvatar, headerText), userInfoBtn, nil)

	s.messageList = widget.NewList(
		func() int { return len(s.state.Messages) },
		func() fyne.CanvasObject { return components.NewMessageItemTemplate() },
		func(i widget.ListItemID, obj fyne.CanvasObject) {
			if i < 0 || i >= len(s.state.Messages) {
				return
			}
			components.BindMessageItem(obj, s.state.Messages[i], s.state.SelectedUser)
		},
	)

	s.emptyState = container.NewCenter(widget.NewLabel("Select a chat to start messaging"))
	s.messageHolder = container.NewMax(container.NewPadded(s.emptyState))

	s.errorLabel = widget.NewLabel("")
	s.errorLabel.Importance = widget.DangerImportance
	s.messageInput = widget.NewMultiLineEntry()
	s.messageInput.SetMinRowsVisible(components.InputMinRows)
	s.messageInput.SetPlaceHolder("Type a message")

	send := widget.NewButtonWithIcon("Send", theme.MailSendIcon(), func() {
		if err := s.controller.SendMessage(context.Background(), s.messageInput.Text); err == nil {
			s.messageInput.SetText("")
		}
	})

	composer := container.NewBorder(s.errorLabel, nil, nil, send, container.NewPadded(s.messageInput))
	conversation := container.NewBorder(header, composer, nil, nil, s.messageHolder)

	s.userInfoHost = container.NewMax(widget.NewLabel("User info is hidden"))
	s.rightSplit = container.NewHSplit(conversation, s.userInfoHost)
	s.rightSplit.SetOffset(1.0)

	return s.rightSplit
}

func (s *MessengerScreen) refresh() {
	s.chatList.Refresh()
	s.headerAvatar.Objects = []fyne.CanvasObject{components.NewAvatar(s.state.SelectedUser, components.AvatarSizeSmall).View()}
	s.headerAvatar.Refresh()

	selected := s.currentChatTitle()
	if selected == "" {
		s.chatTitle.SetText("Select a chat")
		s.chatSubtitle.SetText("No conversation selected")
		s.messageHolder.Objects = []fyne.CanvasObject{s.emptyState}
		s.messageHolder.Refresh()
	} else {
		s.chatTitle.SetText(selected)
		s.chatSubtitle.SetText(fmt.Sprintf("@%s • %d messages", s.state.SelectedUser.Username, len(s.state.Messages)))
		for i := range s.state.Messages {
			s.messageList.SetItemHeight(i, components.BubbleMinHeight)
		}
		s.messageHolder.Objects = []fyne.CanvasObject{container.NewPadded(container.NewVScroll(s.messageList))}
		s.messageHolder.Refresh()
		s.messageList.Refresh()
	}

	if s.state.IsUserInfoOpen {
		s.userInfoHost.Objects = []fyne.CanvasObject{components.BuildUserInfoPanel(s.state.SelectedUser)}
		s.rightSplit.SetOffset(0.74)
	} else {
		s.userInfoHost.Objects = []fyne.CanvasObject{widget.NewLabel("")}
		s.rightSplit.SetOffset(1.0)
	}
	s.userInfoHost.Refresh()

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
