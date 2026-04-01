package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/app"
	"messager/frontend/internal/domain"
)

type MessengerUI struct {
	store        *app.Store
	selectedChat string
	chatList     *widget.List
	messageList  *widget.List
	messages     []domain.Message
	input        *widget.Entry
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

	m.messages = m.store.Messages(m.selectedChat)
	m.messageList = widget.NewList(
		func() int { return len(m.messages) },
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			label.Wrapping = fyne.TextWrapWord
			return label
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			msg := m.messages[i]
			o.(*widget.Label).SetText(fmt.Sprintf("[%s] %s\n%s", msg.Sender.Username, msg.Body, renderDelivery(msg.Delivery)))
		},
	)

	m.input = widget.NewMultiLineEntry()
	m.input.SetPlaceHolder("Введите сообщение...")
	m.input.Wrapping = fyne.TextWrapWord
	m.input.SetMinRowsVisible(2)

	sendBtn := widget.NewButton("Отправить", func() {
		if strings.TrimSpace(m.input.Text) == "" {
			return
		}
		m.store.AppendMessage(m.selectedChat, m.input.Text)
		m.input.SetText("")
		m.refreshMessages()
	})

	settingsBtn := widget.NewButtonWithIcon("", theme.AccountIcon(), func() {
		win := currentWindow()
		if win == nil {
			return
		}
		dialog.ShowInformation("Настройки", "MVP: здесь будут настройки профиля, уведомлений и checker-политики.", win)
	})

	header := container.NewBorder(nil, nil, widget.NewLabel("Чат"), settingsBtn)
	composer := container.NewBorder(nil, nil, nil, sendBtn, m.input)
	right := container.NewBorder(header, composer, nil, nil, container.NewVScroll(m.messageList))
	left := container.NewBorder(nil, nil, nil, nil, m.chatList)

	split := container.NewHSplit(left, right)
	split.SetOffset(0.28)
	return container.New(layout.NewMaxLayout(), split)
}

func (m *MessengerUI) refreshMessages() {
	m.messages = m.store.Messages(m.selectedChat)
	m.messageList.Refresh()
}

func renderDelivery(d domain.MessageDelivery) string {
	if d.CheckerDenied {
		return "❌ Ошибка отправки: " + d.ErrorText
	}

	ticks := strings.Repeat("✓", int(d.Stage))
	if d.Stage < domain.DeliveryStageContactRead {
		ticks += strings.Repeat("·", int(domain.DeliveryStageContactRead-d.Stage))
	}

	legend := "1: checker • 2: approved • 3: sent • 4: read"
	return fmt.Sprintf("%s  (%s)", ticks, legend)
}

func currentWindow() fyne.Window {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return nil
	}
	wins := app.Driver().AllWindows()
	if len(wins) == 0 {
		return nil
	}
	return wins[0]
}
