package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/domain"
)

func ChatItem(chat domain.Chat) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(chat.Title, fyne.TextAlignLeading, fyne.TextStyle{Bold: chat.Pinned})
	preview := ""
	if chat.LastMessage != nil {
		preview = chat.LastMessage.Preview()
	}
	return container.NewBorder(nil, nil, Avatar(firstChar(chat.Title), 28), Badge(chat.UnreadCount), container.NewVBox(title, widget.NewLabel(preview)))
}

func firstChar(v string) string {
	if v == "" {
		return "?"
	}
	return string([]rune(v)[0])
}
