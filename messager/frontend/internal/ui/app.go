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
	store           *app.Store
	selectedChat    string
	allContacts     []domain.Chat
	visibleContacts []domain.Chat
	chatList        *widget.List
	messageList     *widget.List
	messages        []domain.Message
	input           *widget.Entry
}

func NewMessengerUI(store *app.Store) *MessengerUI {
	return &MessengerUI{store: store, selectedChat: "alice"}
}

func (m *MessengerUI) Build() fyne.CanvasObject {
	m.allContacts = m.store.Chats()
	m.visibleContacts = append([]domain.Chat(nil), m.allContacts...)

	search := widget.NewEntry()
	search.SetPlaceHolder("Поиск контактов...")
	search.OnChanged = func(s string) {
		m.filterContacts(s)
	}

	m.chatList = widget.NewList(
		func() int { return len(m.visibleContacts) },
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(m.visibleContacts[i].Title)
		},
	)
	m.chatList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(m.visibleContacts) {
			return
		}
		m.selectedChat = m.visibleContacts[id].ID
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
		if strings.TrimSpace(m.input.Text) == "" {
		if m.input.Text == "" {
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

	header := container.NewBorder(nil, nil, widget.NewLabel("Контакт"), settingsBtn)
	composer := container.NewBorder(nil, nil, nil, sendBtn, m.input)
	right := container.NewBorder(header, composer, nil, nil, container.NewVScroll(m.messageList))
	left := container.NewBorder(search, nil, nil, nil, m.chatList)

	split := container.NewHSplit(left, right)
	split.SetOffset(0.30)
	return container.New(layout.NewMaxLayout(), split)
}

func (m *MessengerUI) filterContacts(query string) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		m.visibleContacts = append([]domain.Chat(nil), m.allContacts...)
		m.chatList.Refresh()
		return
	}

	filtered := make([]domain.Chat, 0, len(m.allContacts))
	for _, c := range m.allContacts {
		if strings.Contains(strings.ToLower(c.Title), q) {
			filtered = append(filtered, c)
		}
	}
	m.visibleContacts = filtered
	m.chatList.Refresh()
}

func (m *MessengerUI) refreshMessages() {
	m.messages = m.store.Messages(m.selectedChat)
	m.messageList.Refresh()
}

func renderDelivery(d domain.MessageDelivery) string {
	if d.CheckerDenied {
		return "❌ Ошибка checker: " + d.ErrorText
	}

	ticks := make([]string, 4)
	for i := 1; i <= 4; i++ {
		if int(d.Stage) >= i {
			ticks[i-1] = "☑"
		} else {
			ticks[i-1] = "☐"
		}
	}

	legend := "1→checker, 2→approved, 3→sent, 4→read"
	return fmt.Sprintf("Статус: %s %s %s %s (%s)", ticks[0], ticks[1], ticks[2], ticks[3], legend)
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
