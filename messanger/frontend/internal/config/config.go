package config

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
)

type AppConfig struct {
	AppID      string
	WindowName string
	WindowSize fyne.Size
	Storage    string
}

func Default() AppConfig {
	home, _ := os.UserHomeDir()
	return AppConfig{AppID: "z.messenger.desktop", WindowName: "Z Messenger", WindowSize: fyne.NewSize(1200, 780), Storage: filepath.Join(home, ".z-messenger", "session.json")}
}
