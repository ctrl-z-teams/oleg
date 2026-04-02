package app

import (
	"context"
	"log"

	fyneapp "fyne.io/fyne/v2/app"
	"messager/frontend/internal/auth"
	"messager/frontend/internal/config"
	"messager/frontend/internal/domain"
	grpcclient "messager/frontend/internal/grpc"
	filestore "messager/frontend/internal/repository/file"
	"messager/frontend/internal/services"
	"messager/frontend/internal/state"
	"messager/frontend/internal/ui/screens"
)

func Run() {
	cfg := config.Default()
	a := fyneapp.NewWithID(cfg.AppID)
	w := a.NewWindow(cfg.WindowName)
	w.Resize(cfg.WindowSize)

	// Initialize storage
	storage := filestore.NewStorage(cfg.Storage)

	// Initialize gRPC clients
	backendClient, err := grpcclient.NewBackendClient(cfg.BackendAddr)
	if err != nil {
		log.Fatalf("Failed to connect to backend: %v", err)
	}
	defer backendClient.Close()

	checkerClient, err := grpcclient.NewCheckerClient(cfg.CheckerAddr)
	if err != nil {
		log.Fatalf("Failed to connect to checker: %v", err)
	}
	defer checkerClient.Close()

	// Initialize services
	authSvc := services.NewRealAuthService(backendClient, storage)
	sessions := auth.NewSessionManager(storage)

	// Create a wrapper for messenger service that will be initialized after login
	messengerWrapper := &MessengerServiceWrapper{
		backendClient: backendClient,
		checkerClient: checkerClient,
		storage:       storage,
		sessions:      sessions,
	}

	store := state.NewStore(authSvc, sessions, messengerWrapper)

	store.SetOnChange(func(st state.AppState) { w.SetContent(screens.Root(store, st)) })
	store.Bootstrap(context.Background())
	w.SetContent(screens.Root(store, store.Snapshot()))
	w.ShowAndRun()
}

// MessengerServiceWrapper wraps the real messenger service and provides ChatService interface
type MessengerServiceWrapper struct {
	backendClient *grpcclient.BackendClient
	checkerClient *grpcclient.CheckerClient
	storage       interface{}
	realService   *services.RealMessengerService
	sessions      *auth.SessionManager
}

func (w *MessengerServiceWrapper) ensureService() {
	if w.realService == nil {
		w.realService = services.NewRealMessengerService(w.backendClient, w.checkerClient)
	}
}

func (w *MessengerServiceWrapper) getAccessToken(ctx context.Context) string {
	if session, ok := w.sessions.Restore(ctx); ok {
		return session.AccessToken
	}
	return ""
}

func (w *MessengerServiceWrapper) getUserJWT(ctx context.Context) string {
	if session, ok := w.sessions.Restore(ctx); ok {
		return session.AccessToken // Using access token as user JWT for checker
	}
	return ""
}

func (w *MessengerServiceWrapper) ListChats(ctx context.Context, filter string) ([]domain.Chat, error) {
	w.ensureService()
	accessToken := w.getAccessToken(ctx)
	return w.realService.ListChats(ctx, accessToken, filter)
}

func (w *MessengerServiceWrapper) ListMessages(ctx context.Context, chatID string, offset, limit int) ([]domain.Message, error) {
	w.ensureService()
	accessToken := w.getAccessToken(ctx)
	return w.realService.ListMessages(ctx, accessToken, chatID, offset, limit)
}

func (w *MessengerServiceWrapper) SendMessage(ctx context.Context, chatID, senderID, text, replyTo string) (domain.Message, error) {
	w.ensureService()
	accessToken := w.getAccessToken(ctx)
	userJWT := w.getUserJWT(ctx)

	// Get recipient ID from chat ID (simplified: use chatID as recipientID)
	recipientID := chatID

	return w.realService.SendMessage(ctx, accessToken, userJWT, senderID, chatID, recipientID, text, replyTo)
}

func (w *MessengerServiceWrapper) RetryMessage(ctx context.Context, chatID, messageID string) error {
	w.ensureService()
	return w.realService.RetryMessage(ctx, chatID, messageID)
}

func (w *MessengerServiceWrapper) EditMessage(ctx context.Context, chatID, messageID, text string) error {
	w.ensureService()
	return w.realService.EditMessage(ctx, chatID, messageID, text)
}

func (w *MessengerServiceWrapper) DeleteMessage(ctx context.Context, chatID, messageID string) error {
	w.ensureService()
	return w.realService.DeleteMessage(ctx, chatID, messageID)
}

func (w *MessengerServiceWrapper) SetTyping(ctx context.Context, chatID, userID string, active bool) error {
	w.ensureService()
	return w.realService.SetTyping(ctx, chatID, userID, active)
}
