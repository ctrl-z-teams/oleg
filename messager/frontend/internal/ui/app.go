package ui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/app"
	"messager/frontend/internal/domain"
)

var (
	checkerOnColor = color.NRGBA{R: 245, G: 158, B: 11, A: 255}
	userOnColor    = color.NRGBA{R: 34, G: 197, B: 94, A: 255}
	offColor       = color.NRGBA{R: 203, G: 213, B: 225, A: 255}
	bubbleColor    = color.NRGBA{R: 248, G: 250, B: 252, A: 255}
	bubbleErrColor = color.NRGBA{R: 254, G: 242, B: 242, A: 255}
)

type messageItem struct {
	*fyne.Container
	name      *widget.Label
	body      *widget.Label
	bubbleBG  *canvas.Rectangle
	checkMark []*canvas.Circle
}

func newMessageItem() *messageItem {
	name := widget.NewLabel("")
	name.TextStyle = fyne.TextStyle{Bold: true}

	body := widget.NewLabel("")
	body.Wrapping = fyne.TextWrapWord

	bg := canvas.NewRectangle(bubbleColor)
	bubble := container.NewStack(bg, container.NewPadded(body))

	marks := make([]*canvas.Circle, 0, 4)
	markObjects := make([]fyne.CanvasObject, 0, 4)
	for i := 0; i < 4; i++ {
		circle, circleObj := newMark()
		marks = append(marks, circle)
		markObjects = append(markObjects, circleObj)
	}
	checkItems := append([]fyne.CanvasObject{layout.NewSpacer()}, markObjects...)
	checks := container.NewHBox(checkItems...)

	root := container.NewVBox(name, bubble, checks)
	return &messageItem{Container: root, name: name, body: body, bubbleBG: bg, checkMark: marks}
}

func newMark() (*canvas.Circle, fyne.CanvasObject) {
	c := canvas.NewCircle(offColor)
	return c, container.NewGridWrap(fyne.NewSize(8, 8), c)
}

func (m *messageItem) Bind(msg domain.Message) {
	m.name.SetText(msg.Sender.Username)
	m.body.SetText(msg.Body)

	if msg.Delivery.CheckerDenied {
		m.bubbleBG.FillColor = bubbleErrColor
	} else {
		m.bubbleBG.FillColor = bubbleColor
	}
	m.bubbleBG.Refresh()

	for i := 0; i < 4; i++ {
		isOn := int(msg.Delivery.Stage) >= i+1
		if !isOn {
			m.checkMark[i].FillColor = offColor
			m.checkMark[i].Refresh()
			continue
		}
		if i < 2 {
			m.checkMark[i].FillColor = checkerOnColor
		} else {
			m.checkMark[i].FillColor = userOnColor
		}
		m.checkMark[i].Refresh()
	}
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
		func() fyne.CanvasObject { return newMessageItem() },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*messageItem).Bind(m.messages[i])
		},
	)
	m.applyMessageHeights()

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
	m.applyMessageHeights()
	m.messageList.Refresh()
}

func (m *MessengerUI) applyMessageHeights() {
	if m.messageList == nil {
		return
	}
	for i := range m.messages {
		m.messageList.SetItemHeight(i, 90)
	}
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
