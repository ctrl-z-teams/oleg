package bootstrap

import (
	"context"

	fyneapp "fyne.io/fyne/v2/app"
	"messager/frontend/internal/config"
	"messager/frontend/internal/services/mock"
	"messager/frontend/internal/state"
	theme2 "messager/frontend/internal/theme"
	"messager/frontend/internal/ui/screens"
)

func Run() {
	cfg := config.Default()
	a := fyneapp.NewWithID(cfg.AppID)
	a.Settings().SetTheme(theme2.MessengerTheme{})

	authController := state.NewAuthController(mock.NewAuthService())
	messengerController := state.NewController(mock.NewMessengerService())
	_ = messengerController.Start(context.Background())
	defer messengerController.Stop()

	w := a.NewWindow(cfg.WindowName)
	w.Resize(cfg.WindowSize)
	w.SetContent(screens.NewRootScreen(authController, messengerController).Build())
	w.ShowAndRun()
}
