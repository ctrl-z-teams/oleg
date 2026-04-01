package components

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/domain"
)

func BuildUserInfoPanel(user domain.User) fyne.CanvasObject {
	avatar := NewAvatar(user, 72).View()
	name := widget.NewLabelWithStyle(user.DisplayName, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	handle := widget.NewLabel(fmt.Sprintf("@%s", user.Username))
	id := widget.NewLabel(fmt.Sprintf("id: %s", user.ID))
	status := widget.NewLabel(fmt.Sprintf("status: %s", user.Status))
	about := widget.NewLabel(fmt.Sprintf("about: %s", user.About))
	about.Wrapping = fyne.TextWrapWord

	return container.NewPadded(container.NewVBox(
		widget.NewLabelWithStyle("User info", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		avatar,
		name,
		handle,
		id,
		status,
		widget.NewSeparator(),
		about,
		widget.NewSeparator(),
		widget.NewLabel("TODO: backend profile fields (phone, roles, preferences)."),
	))
}
