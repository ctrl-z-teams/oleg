package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func Composer(onSend func(string)) (*widget.Entry, fyne.CanvasObject) {
	entry := widget.NewMultiLineEntry()
	entry.SetPlaceHolder("Write message...")
	entry.Wrapping = fyne.TextWrapWord
	send := widget.NewButtonWithIcon("Send", theme.MailSendIcon(), func() { onSend(entry.Text); entry.SetText("") })
	entry.OnSubmitted = func(s string) { onSend(s); entry.SetText("") }
	return entry, container.NewBorder(nil, nil, nil, send, entry)
}
