package screens

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/domain"
	"messager/frontend/internal/state"
)

type AuthScreen struct {
	controller *state.AuthController
	state      state.AuthState

	modeSelect *widget.RadioGroup
	formHost   *fyne.Container

	loginField    *widget.Entry
	loginPassword *widget.Entry

	registerName     *widget.Entry
	registerEmail    *widget.Entry
	registerPassword *widget.Entry
	registerConfirm  *widget.Entry

	errorLbl *widget.Label
}

func NewAuthScreen(controller *state.AuthController) *AuthScreen {
	return &AuthScreen{controller: controller, state: controller.Snapshot()}
}

func (s *AuthScreen) Build() fyne.CanvasObject {
	title := widget.NewLabelWithStyle("Welcome", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	subtitle := widget.NewLabel("Log in or create an account to continue")

	s.modeSelect = widget.NewRadioGroup([]string{"Log In", "Sign Up"}, func(choice string) {
		if choice == "Sign Up" {
			s.controller.SetMode(domain.AuthModeRegister)
			return
		}
		s.controller.SetMode(domain.AuthModeLogin)
	})
	s.modeSelect.Horizontal = true

	s.errorLbl = widget.NewLabel("")
	s.errorLbl.Importance = widget.DangerImportance

	s.formHost = container.NewMax()
	content := container.NewVBox(title, subtitle, widget.NewSeparator(), s.modeSelect, s.formHost, s.errorLbl)
	card := widget.NewCard("", "", content)

	s.refresh()
	return container.NewCenter(container.NewGridWrap(fyne.NewSize(460, 380), card))
}

func (s *AuthScreen) loginForm() fyne.CanvasObject {
	s.loginField = widget.NewEntry()
	s.loginField.SetPlaceHolder("Username or email")
	s.loginPassword = widget.NewPasswordEntry()
	s.loginPassword.SetPlaceHolder("Password")

	submit := widget.NewButtonWithIcon("Log In", theme.LoginIcon(), func() {
		s.controller.SignIn(context.Background(), s.loginField.Text, s.loginPassword.Text)
	})

	return container.NewVBox(s.loginField, s.loginPassword, submit)
}

func (s *AuthScreen) registerForm() fyne.CanvasObject {
	s.registerName = widget.NewEntry()
	s.registerName.SetPlaceHolder("Display name")
	s.registerEmail = widget.NewEntry()
	s.registerEmail.SetPlaceHolder("Email")
	s.registerPassword = widget.NewPasswordEntry()
	s.registerPassword.SetPlaceHolder("Password")
	s.registerConfirm = widget.NewPasswordEntry()
	s.registerConfirm.SetPlaceHolder("Confirm password")

	submit := widget.NewButtonWithIcon("Sign Up", theme.ConfirmIcon(), func() {
		s.controller.Register(context.Background(), s.registerName.Text, s.registerEmail.Text, s.registerPassword.Text, s.registerConfirm.Text)
	})

	return container.NewVBox(s.registerName, s.registerEmail, s.registerPassword, s.registerConfirm, submit)
}

func (s *AuthScreen) refresh() {
	if s.state.Mode == domain.AuthModeRegister {
		s.modeSelect.SetSelected("Sign Up")
		s.formHost.Objects = []fyne.CanvasObject{s.registerForm()}
	} else {
		s.modeSelect.SetSelected("Log In")
		s.formHost.Objects = []fyne.CanvasObject{s.loginForm()}
	}
	s.formHost.Refresh()
	s.errorLbl.SetText(s.state.ValidationError)
}

func (s *AuthScreen) SetState(next state.AuthState) {
	s.state = next
	s.refresh()
}
