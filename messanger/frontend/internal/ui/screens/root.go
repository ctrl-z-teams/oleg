package screens

import (
	"fyne.io/fyne/v2"
	"messager/frontend/internal/state"
)

func Root(store *state.Store, st state.AppState) fyne.CanvasObject {
	if st.Auth.Session.AccessToken == "" {
		return AuthScreen(store, st)
	}
	return MessengerScreen(store, st)
}
