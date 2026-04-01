package components

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/domain"
)

var avatarBg = color.NRGBA{R: 59, G: 130, B: 246, A: 255}

type Avatar struct {
	user domain.User
	size float32
}

func NewAvatar(user domain.User, size float32) *Avatar {
	return &Avatar{user: user, size: size}
}

func (a *Avatar) View() fyne.CanvasObject {
	circle := canvas.NewCircle(avatarBg)
	circle.SetMinSize(fyne.NewSize(a.size, a.size))

	initials := widget.NewLabel(a.user.Initials())
	initials.Alignment = fyne.TextAlignCenter
	initials.TextStyle = fyne.TextStyle{Bold: true}

	return container.NewStack(circle, container.NewCenter(initials))
}
