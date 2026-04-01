package main

import (
	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"messager/frontend/internal/app"
	"messager/frontend/internal/ui"
)

func main() {
	a := fyneapp.NewWithID("z.messenger.desktop")
	w := a.NewWindow("Z Messenger")
	w.Resize(fyne.NewSize(1024, 700))

	store := app.NewStore()
	messenger := ui.NewMessengerUI(store)
	w.SetContent(messenger.Build())

	w.ShowAndRun()
}
