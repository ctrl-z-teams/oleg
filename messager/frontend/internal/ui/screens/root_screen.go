package screens

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"messager/frontend/internal/state"
)

type RootScreen struct {
	authController      *state.AuthController
	messengerController *state.Controller

	host             *fyne.Container
	authScreen       *AuthScreen
	messengerScreen  *MessengerScreen
	authContent      fyne.CanvasObject
	messengerContent fyne.CanvasObject
	currentAuthState state.AuthState
}

func NewRootScreen(authController *state.AuthController, messengerController *state.Controller) *RootScreen {
	return &RootScreen{
		authController:      authController,
		messengerController: messengerController,
		currentAuthState:    authController.Snapshot(),
	}
}

func (r *RootScreen) Build() fyne.CanvasObject {
	r.host = container.NewMax()
	r.authScreen = NewAuthScreen(r.authController)
	r.messengerScreen = NewMessengerScreen(r.messengerController, func() {
		r.authController.SignOut(context.Background())
	})
	r.authContent = r.authScreen.Build()
	r.messengerContent = r.messengerScreen.Build()

	r.authController.SetOnChange(func(next state.AuthState) {
		fyne.Do(func() {
			r.currentAuthState = next
			r.authScreen.SetState(next)
			r.refresh()
		})
	})

	r.authScreen.SetState(r.currentAuthState)
	r.refresh()
	return r.host
}

func (r *RootScreen) refresh() {
	if r.currentAuthState.Session == nil {
		r.host.Objects = []fyne.CanvasObject{r.authContent}
	} else {
		r.host.Objects = []fyne.CanvasObject{r.messengerContent}
	}
	r.host.Refresh()
}
