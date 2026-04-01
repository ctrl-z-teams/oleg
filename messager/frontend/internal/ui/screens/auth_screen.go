package screens

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/state"
)

type AuthScreen struct {
	controller *state.AuthController
	state      state.AuthState

	username *widget.Entry
	password *widget.Entry
	errorLbl *widget.Label
}

func NewAuthScreen(controller *state.AuthController) *AuthScreen {
	return &AuthScreen{controller: controller, state: controller.Snapshot()}
}

func (s *AuthScreen) Build() fyne.CanvasObject {
	title := widget.NewLabelWithStyle("Welcome back", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	subtitle := widget.NewLabel("Sign in to continue to Messenger")

	s.username = widget.NewEntry()
	s.username.SetPlaceHolder("Username or email")
	s.password = widget.NewPasswordEntry()
	s.password.SetPlaceHolder("Password")

	s.errorLbl = widget.NewLabel("")
	s.errorLbl.Importance = widget.DangerImportance

	submit := widget.NewButtonWithIcon("Sign In", theme.LoginIcon(), func() {
		s.controller.SignIn(context.Background(), s.username.Text, s.password.Text)
	})

	card := widget.NewCard("", "", container.NewVBox(
		title,
		subtitle,
		widget.NewSeparator(),
		s.username,
		s.password,
		s.errorLbl,
		submit,
	))

	return container.NewCenter(container.NewGridWrap(fyne.NewSize(420, 320), card))
}

func (s *AuthScreen) refresh() {
	s.errorLbl.SetText(s.state.ValidationError)
}

func (s *AuthScreen) SetState(next state.AuthState) {
	s.state = next
	s.refresh()
}
