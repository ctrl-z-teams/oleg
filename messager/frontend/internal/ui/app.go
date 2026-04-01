package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/app"
)

type MessengerUI struct {
	store         *app.Store
	selectedChat  string
	chatList      *widget.List
	messagesLabel *widget.Label
	input         *widget.Entry
}

func NewMessengerUI(store *app.Store) *MessengerUI {
	return &MessengerUI{store: store, selectedChat: "general"}
}

func (m *MessengerUI) Build() fyne.CanvasObject {
	chats := m.store.Chats()

	m.chatList = widget.NewList(
		func() int { return len(chats) },
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(chats[i].Title)
		},
	)
	m.chatList.OnSelected = func(id widget.ListItemID) {
		m.selectedChat = chats[id].ID
		m.refreshMessages()
	}

	m.messagesLabel = widget.NewLabel("")
	m.messagesLabel.Wrapping = fyne.TextWrapWord
	m.refreshMessages()

	m.input = widget.NewMultiLineEntry()
	m.input.SetPlaceHolder("Введите сообщение...")
	m.input.Wrapping = fyne.TextWrapWord
	m.input.SetMinRowsVisible(2)

	sendBtn := widget.NewButton("Отправить", func() {
		if m.input.Text == "" {
			return
		}
		m.store.AppendMessage(m.selectedChat, m.input.Text)
		m.input.SetText("")
		m.refreshMessages()
	})

	composer := container.NewBorder(nil, nil, nil, sendBtn, m.input)
	right := container.NewBorder(widget.NewLabel("Чат"), composer, nil, nil, container.NewVScroll(m.messagesLabel))

	return container.NewHSplit(container.NewBorder(nil, nil, nil, nil, m.chatList), right)
}

func (m *MessengerUI) refreshMessages() {
	msgs := m.store.Messages(m.selectedChat)
	if len(msgs) == 0 {
		m.messagesLabel.SetText("Пока нет сообщений")
		return
	}

	text := ""
	for _, msg := range msgs {
		text += fmt.Sprintf("[%s] %s\n", msg.Sender.Username, msg.Body)
	}
	m.messagesLabel.SetText(text)
}
