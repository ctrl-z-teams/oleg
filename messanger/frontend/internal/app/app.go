package app

import (
	"context"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"messager/frontend/internal/auth"
	"messager/frontend/internal/config"
	filestore "messager/frontend/internal/repository/file"
	"messager/frontend/internal/services"
	"messager/frontend/internal/state"
	"messager/frontend/internal/transport/mock"
	"messager/frontend/internal/ui/screens"
)

func Run() {
	cfg := config.Default()
	a := fyneapp.NewWithID(cfg.AppID)
	w := a.NewWindow(cfg.WindowName)
	w.Resize(cfg.WindowSize)

	storage := filestore.NewStorage(cfg.Storage)
	realtime := mock.NewRealtimeClient()
	chatSvc := services.NewService(storage, realtime)
	authSvc := auth.NewMockAuthService(storage)
	sessions := auth.NewSessionManager(storage)
	store := state.NewStore(authSvc, sessions, chatSvc)

	store.SetOnChange(func(st state.AppState) {
		fyne.Do(func() {
			w.SetContent(screens.Root(store, st))
		})
	})
	store.Bootstrap(context.Background())
	w.SetContent(screens.Root(store, store.Snapshot()))
	w.ShowAndRun()
}
