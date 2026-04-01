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

	controller := state.NewController(mock.NewMessengerService())
	_ = controller.Start(context.Background())
	defer controller.Stop()

	w := a.NewWindow(cfg.WindowName)
	w.Resize(cfg.WindowSize)
	w.SetContent(screens.NewMessengerScreen(controller).Build())
	w.ShowAndRun()
}
