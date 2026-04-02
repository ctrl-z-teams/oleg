package components

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/domain"
)

func MessageBubble(msg domain.Message, mine bool) fyne.CanvasObject {
	text := widget.NewRichTextFromMarkdown(msg.Preview())
	meta := widget.NewLabel(fmt.Sprintf("%s • %s", msg.CreatedAt.Format("15:04"), msg.Status))
	bubble := container.NewVBox(text, meta)
	if mine {
		return container.NewHBox(widget.NewLabel(""), bubble)
	}
	return container.NewHBox(bubble, widget.NewLabel(""))
}
