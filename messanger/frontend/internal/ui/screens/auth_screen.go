package screens

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/state"
)

func AuthScreen(store *state.Store, st state.AppState) fyne.CanvasObject {
	username := widget.NewEntry()
	password := widget.NewPasswordEntry()
	displayName := widget.NewEntry()
	remember := widget.NewCheck("Remember me", nil)
	remember.SetChecked(st.Auth.RememberMe)
	errorLabel := widget.NewLabel(st.Auth.Error)

	submit := widget.NewButton("Login", func() {
		store.Login(context.Background(), username.Text, password.Text, remember.Checked)
	})
	toggle := widget.NewButton("Switch mode", func() {
		if st.Auth.Mode == "login" {
			store.SetAuthMode("register")
		} else {
			store.SetAuthMode("login")
		}
	})
	form := container.NewVBox(widget.NewLabelWithStyle("Welcome", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}), username, password, remember)
	if st.Auth.Mode == "register" {
		submit.SetText("Register")
		submit.OnTapped = func() { store.Register(context.Background(), username.Text, password.Text, displayName.Text) }
		form.Add(displayName)
	}
	form.Add(submit)
	form.Add(toggle)
	form.Add(errorLabel)
	return container.NewCenter(container.NewPadded(form))
}
