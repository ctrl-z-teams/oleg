package config

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
)

type AppConfig struct {
	AppID            string
	WindowName       string
	WindowSize       fyne.Size
	Storage          string
	BackendAddr      string
	CheckerAddr      string
	CheckerJWTSecret string
}

func Default() AppConfig {
	home, _ := os.UserHomeDir()
	backendAddr := os.Getenv("BACKEND_ADDR")
	if backendAddr == "" {
		backendAddr = "localhost:50051"
	}
	checkerAddr := os.Getenv("CHECKER_ADDR")
	if checkerAddr == "" {
		checkerAddr = "localhost:50052"
	}
	return AppConfig{
		AppID:            "z.messenger.desktop",
		WindowName:       "Z Messenger",
		WindowSize:       fyne.NewSize(1200, 780),
		Storage:          filepath.Join(home, ".z-messenger", "session.json"),
		BackendAddr:      backendAddr,
		CheckerAddr:      checkerAddr,
		CheckerJWTSecret: "ppppppp",
	}
}
