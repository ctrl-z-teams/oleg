package screens

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"messager/frontend/internal/state"
	"messager/frontend/internal/ui/components"
)

func MessengerScreen(store *state.Store, st state.AppState) fyne.CanvasObject {
	header := components.HeaderBar("Messenger", "production-ready mock", func() { store.Logout(context.Background()) })
	search := widget.NewEntry()
	search.SetPlaceHolder("Search chats")
	search.OnChanged = func(s string) { store.SetFilter(context.Background(), s) }

	chatList := widget.NewList(
		func() int { return len(st.ChatList.Items) },
		func() fyne.CanvasObject { return container.NewHBox(widget.NewLabel("chat")) },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			row := o.(*fyne.Container)
			row.Objects = []fyne.CanvasObject{components.ChatItem(st.ChatList.Items[i])}
			row.Refresh()
		},
	)
	chatList.OnSelected = func(id widget.ListItemID) { store.SelectChat(context.Background(), st.ChatList.Items[id].ID) }

	messageCol := container.NewVBox()
	for _, m := range st.Chat.Messages {
		mine := m.SenderID == st.Auth.Session.User.ID
		messageCol.Add(components.MessageBubble(m, mine))
	}
	messageBox := container.NewVScroll(messageCol)

	// Create composer with error handling
	_, composer := components.Composer(func(text string) {
		store.SendMessage(context.Background(), text)
	})

	mainContent := container.NewBorder(header, composer, nil, nil, messageBox)
	if st.Chat.Offline {
		mainContent = container.NewBorder(widget.NewLabel("Offline mode"), composer, nil, nil, messageBox)
	}

	// Show validation error if present
	if st.Chat.Error != "" {
		// Get current window to show dialog
		win := fyne.CurrentApp().Driver().AllWindows()[0]
		dialog.ShowInformation("Ошибка валидации", st.Chat.Error, win)
	}

	left := container.NewBorder(search, nil, nil, nil, chatList)
	return container.NewHSplit(left, mainContent)
}
