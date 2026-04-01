package config

import "fyne.io/fyne/v2"

type AppConfig struct {
	AppID      string
	WindowName string
	WindowSize fyne.Size
}

func Default() AppConfig {
	return AppConfig{
		AppID:      "z.messenger.desktop",
		WindowName: "Z Messenger",
		WindowSize: fyne.NewSize(1140, 760),
	}
}
