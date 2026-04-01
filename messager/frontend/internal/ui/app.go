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

type contactListItem struct {
	*fyne.Container
	name    *widget.Label
	preview *widget.Label
}

func newContactListItem() *contactListItem {
	name := widget.NewLabel("")
	name.TextStyle = fyne.TextStyle{Bold: true}
	preview := widget.NewLabel("")
	preview.TextStyle = fyne.TextStyle{Italic: true}
	preview.Truncation = fyne.TextTruncateEllipsis
	row := container.NewVBox(name, preview)
	return &contactListItem{Container: row, name: name, preview: preview}
}

type messageListItem struct {
	*fyne.Container
	header *widget.Label
	body   *widget.Label
	status *widget.Label
}

func newMessageListItem() *messageListItem {
	header := widget.NewLabel("")
	header.TextStyle = fyne.TextStyle{Bold: true}
	body := widget.NewLabel("")
	body.Wrapping = fyne.TextWrapWord
	status := widget.NewLabel("")
	status.TextStyle = fyne.TextStyle{Italic: true}
	row := container.NewVBox(header, body, status)
	return &messageListItem{Container: row, header: header, body: body, status: status}
}

type MessengerUI struct {
	store           *app.Store
	selectedChat    string
	allContacts     []domain.Chat
	visibleContacts []domain.Chat
	chatList        *widget.List
	messageList     *widget.List
	messages        []domain.Message
	input           *widget.Entry
	titleLabel      *widget.Label
	statusLabel     *widget.Label
}

func NewMessengerUI(store *app.Store) *MessengerUI {
	return &MessengerUI{store: store, selectedChat: "alice"}
}

func (m *MessengerUI) Build() fyne.CanvasObject {
	m.allContacts = m.store.Chats()
	m.visibleContacts = append([]domain.Chat(nil), m.allContacts...)

	profileName := widget.NewLabelWithStyle("You", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	profileSubtitle := widget.NewLabel("Desktop messenger")
	profile := container.NewBorder(nil, nil, widget.NewIcon(theme.AccountIcon()), nil, container.NewVBox(profileName, profileSubtitle))

	search := widget.NewEntry()
	search.SetPlaceHolder("Поиск контактов...")
	search.OnChanged = func(s string) {
		m.filterContacts(s)
	}

	m.chatList = widget.NewList(
		func() int { return len(m.visibleContacts) },
		func() fyne.CanvasObject { return newContactListItem() },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			item := o.(*contactListItem)
			contact := m.visibleContacts[i]
			item.name.SetText(contact.Title)
			item.preview.SetText(m.lastMessagePreview(contact.ID))
		},
	)
	m.chatList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(m.visibleContacts) {
			return
		}
		m.selectedChat = m.visibleContacts[id].ID
		m.refreshMessages()
		m.refreshHeader()
	}

	contactsPanel := container.NewBorder(profile, nil, nil, nil, container.NewBorder(search, nil, nil, nil, m.chatList))

	m.titleLabel = widget.NewLabel("")
	m.titleLabel.TextStyle = fyne.TextStyle{Bold: true}
	m.statusLabel = widget.NewLabel("")
	headerText := container.NewVBox(m.titleLabel, m.statusLabel)
	header := container.NewBorder(nil, nil, headerText, container.NewHBox(
		widget.NewButtonWithIcon("", theme.MailSendIcon(), func() {}),
		widget.NewButtonWithIcon("", theme.InfoIcon(), func() {
			win := currentWindow()
			if win != nil {
				dialog.ShowInformation("Информация", "Серьезная версия UI: отдельные панели контактов, сообщений и composer.", win)
			}
		}),
	), nil)

	m.messages = m.store.Messages(m.selectedChat)
	m.messageList = widget.NewList(
		func() int { return len(m.messages) },
		func() fyne.CanvasObject { return newMessageListItem() },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			item := o.(*messageListItem)
			msg := m.messages[i]
			timeLabel := msg.CreatedAt.Format("15:04")
			item.header.SetText(fmt.Sprintf("%s • %s", msg.Sender.Username, timeLabel))
			item.body.SetText(msg.Body)
			item.status.SetText(renderDelivery(msg.Delivery))
		},
	)
	for i := range m.messages {
		m.messageList.SetItemHeight(i, 78)
	}

	m.input = widget.NewMultiLineEntry()
	m.input.SetPlaceHolder("Напишите сообщение…")
	m.input.Wrapping = fyne.TextWrapWord
	m.input.SetMinRowsVisible(3)

	sendBtn := widget.NewButtonWithIcon("Отправить", theme.MailSendIcon(), func() {
		if strings.TrimSpace(m.input.Text) == "" {
			return
		}
		m.store.AppendMessage(m.selectedChat, m.input.Text)
		m.input.SetText("")
		m.refreshMessages()
		m.chatList.Refresh()
	})

	composer := container.NewBorder(nil, nil, nil, sendBtn, m.input)
	right := container.NewBorder(header, composer, nil, nil, container.NewVScroll(m.messageList))

	split := container.NewHSplit(contactsPanel, right)
	split.SetOffset(0.30)

	m.refreshHeader()
	return container.New(layout.NewMaxLayout(), split)
}

func (m *MessengerUI) refreshMessages() {
	m.messages = m.store.Messages(m.selectedChat)
	for i := range m.messages {
		m.messageList.SetItemHeight(i, 78)
	}
	m.messageList.Refresh()
}

func (m *MessengerUI) refreshHeader() {
	m.titleLabel.SetText(m.contactTitleByID(m.selectedChat))
	m.statusLabel.SetText("online")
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

func (m *MessengerUI) lastMessagePreview(chatID string) string {
	msgs := m.store.Messages(chatID)
	if len(msgs) == 0 {
		return "Нет сообщений"
	}
	last := msgs[len(msgs)-1]
	preview := strings.TrimSpace(last.Body)
	if preview == "" {
		preview = "Пустое сообщение"
	}
	if len([]rune(preview)) > 32 {
		preview = string([]rune(preview)[:32]) + "…"
	}
	return preview
}

func (m *MessengerUI) contactTitleByID(id string) string {
	for _, c := range m.allContacts {
		if c.ID == id {
			return c.Title
		}
	}
	return "Чат"
}

func renderDelivery(d domain.MessageDelivery) string {
	if d.CheckerDenied {
		return "Отклонено checker"
	}
	if d.Stage >= domain.DeliveryStageContactRead {
		return "Прочитано"
	}
	if d.Stage >= domain.DeliveryStageContactSent {
		return "Доставлено"
	}
	if d.Stage >= domain.DeliveryStageCheckerApproved {
		return "Одобрено checker"
	}
	return "В проверке"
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
