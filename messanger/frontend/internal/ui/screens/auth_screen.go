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
	username.SetPlaceHolder("Enter username")
	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Enter password")
	displayName := widget.NewEntry()
	displayName.SetPlaceHolder("Enter display name")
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
	titleText := "Login"
	toggleText := "No account? Create one"
	form := container.NewVBox(
		widget.NewLabelWithStyle("Welcome", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel("Username"),
		username,
		widget.NewLabel("Password"),
		password,
		remember,
	)
	if st.Auth.Mode == "register" {
		titleText = "Register"
		toggleText = "Already have an account? Sign in"
		submit.SetText("Register")
		submit.OnTapped = func() { store.Register(context.Background(), username.Text, password.Text, displayName.Text) }
		form.Add(widget.NewLabel("Display name"))
		form.Add(displayName)
	}
	form.Objects[0] = widget.NewLabelWithStyle(titleText, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	toggle.SetText(toggleText)
	if st.Auth.Loading {
		submit.Disable()
		toggle.Disable()
	} else {
		submit.Enable()
		toggle.Enable()
	}
	form.Add(submit)
	form.Add(toggle)
	form.Add(errorLabel)
	return container.NewCenter(container.NewPadded(form))
}
