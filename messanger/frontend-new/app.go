package main

import (
	"context"
	"fmt"
	"frontend-new/internal/grpc"
	"frontend-new/internal/models"
	"frontend-new/internal/services"
)

// App struct
type App struct {
	ctx              context.Context
	backendClient    *grpc.BackendClient
	checkerClient    *grpc.CheckerClient
	authService      *services.AuthService
	messengerService *services.MessengerService
	currentUser      *models.User
	accessToken      string
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Получаем адреса из переменных окружения или используем дефолтные
	backendAddr := "localhost:50051"
	checkerAddr := "localhost:50052"

	fmt.Printf("[STARTUP] Connecting to backend at %s\n", backendAddr)
	fmt.Printf("[STARTUP] Connecting to checker at %s\n", checkerAddr)

	// Инициализируем gRPC клиенты
	var err error
	a.backendClient, err = grpc.NewBackendClient(backendAddr)
	if err != nil {
		fmt.Printf("[ERROR] Failed to connect to backend: %v\n", err)
		return
	}
	fmt.Printf("[SUCCESS] Connected to backend\n")

	a.checkerClient, err = grpc.NewCheckerClient(checkerAddr)
	if err != nil {
		fmt.Printf("[ERROR] Failed to connect to checker: %v\n", err)
		return
	}
	fmt.Printf("[SUCCESS] Connected to checker\n")

	// Инициализируем сервисы
	a.authService = services.NewAuthService(a.backendClient)
	a.messengerService = services.NewMessengerService(a.backendClient, a.checkerClient)
	fmt.Printf("[STARTUP] Services initialized\n")
}

// ConnectToServer подключается к серверу с указанным адресом
func (a *App) ConnectToServer(backendAddr, checkerAddr string) error {
	if backendAddr == "" {
		backendAddr = "localhost:50051"
	}
	if checkerAddr == "" {
		checkerAddr = "localhost:50052"
	}

	fmt.Printf("[CONNECT] Connecting to backend at %s\n", backendAddr)
	fmt.Printf("[CONNECT] Connecting to checker at %s\n", checkerAddr)

	// Закрываем старые подключения если есть
	if a.backendClient != nil {
		a.backendClient.Close()
	}
	if a.checkerClient != nil {
		a.checkerClient.Close()
	}

	// Инициализируем gRPC клиенты
	var err error
	a.backendClient, err = grpc.NewBackendClient(backendAddr)
	if err != nil {
		fmt.Printf("[ERROR] Failed to connect to backend: %v\n", err)
		return fmt.Errorf("failed to connect to backend: %w", err)
	}
	fmt.Printf("[SUCCESS] Connected to backend\n")

	a.checkerClient, err = grpc.NewCheckerClient(checkerAddr)
	if err != nil {
		fmt.Printf("[ERROR] Failed to connect to checker: %v\n", err)
		return fmt.Errorf("failed to connect to checker: %w", err)
	}
	fmt.Printf("[SUCCESS] Connected to checker\n")

	// Инициализируем сервисы
	a.authService = services.NewAuthService(a.backendClient)
	a.messengerService = services.NewMessengerService(a.backendClient, a.checkerClient)
	fmt.Printf("[SUCCESS] Services initialized\n")

	return nil
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	if a.backendClient != nil {
		a.backendClient.Close()
	}
	if a.checkerClient != nil {
		a.checkerClient.Close()
	}
}

// Login авторизует пользователя
func (a *App) Login(username, password string) (*models.AuthResponse, error) {
	fmt.Printf("[LOGIN] Attempting login for user: %s\n", username)
	resp, err := a.authService.Login(context.Background(), username, password)
	if err != nil {
		fmt.Printf("[LOGIN ERROR] %v\n", err)
		return nil, err
	}

	a.currentUser = resp.User
	a.accessToken = resp.AccessToken
	fmt.Printf("[LOGIN SUCCESS] User: %s, ID: %s\n", resp.User.Username, resp.User.ID)
	return resp, nil
}

// Register регистрирует нового пользователя
func (a *App) Register(username, email, password string) (*models.AuthResponse, error) {
	fmt.Printf("[REGISTER] Attempting registration for user: %s, email: %s\n", username, email)
	resp, err := a.authService.Register(context.Background(), username, email, password)
	if err != nil {
		fmt.Printf("[REGISTER ERROR] %v\n", err)
		return nil, err
	}

	a.currentUser = resp.User
	a.accessToken = resp.AccessToken
	fmt.Printf("[REGISTER SUCCESS] User: %s, ID: %s\n", resp.User.Username, resp.User.ID)
	return resp, nil
}

// Logout выход из системы
func (a *App) Logout() error {
	a.currentUser = nil
	a.accessToken = ""
	return nil
}

// GetCurrentUser возвращает текущего пользователя
func (a *App) GetCurrentUser() *models.User {
	return a.currentUser
}

// SendMessage отправляет сообщение (с проверкой через checker)
func (a *App) SendMessage(recipientID, text string) (*models.Message, error) {
	if a.currentUser == nil {
		fmt.Printf("[SEND ERROR] Not authenticated\n")
		return nil, fmt.Errorf("not authenticated")
	}

	fmt.Printf("[SEND] User: %s -> Recipient: %s, Text: %s\n", a.currentUser.ID, recipientID, text)

	msg, err := a.messengerService.SendMessage(
		context.Background(),
		a.accessToken,
		a.currentUser.ID,
		recipientID,
		text,
	)

	// Проверяем, является ли ошибка ValidationError
	if err != nil {
		if valErr, ok := err.(*models.ValidationError); ok {
			fmt.Printf("[VALIDATION FAILED] %s\n", valErr.Comment)
			// Возвращаем сообщение с флагом ошибки валидации
			return &models.Message{
				TextContent:     text,
				CheckerComment:  valErr.Comment,
				ValidationError: true,
			}, nil
		}
		fmt.Printf("[SEND ERROR] %v\n", err)
		return nil, err
	}

	fmt.Printf("[SEND SUCCESS] Message ID: %s\n", msg.ID)
	return msg, nil
}

// GetConversations возвращает список чатов
func (a *App) GetConversations() ([]*models.Conversation, error) {
	if a.currentUser == nil {
		fmt.Printf("[GET CONVERSATIONS ERROR] Not authenticated\n")
		return nil, fmt.Errorf("not authenticated")
	}

	fmt.Printf("[GET CONVERSATIONS] User: %s\n", a.currentUser.ID)
	convs, err := a.messengerService.GetConversations(context.Background(), a.accessToken)
	if err != nil {
		fmt.Printf("[GET CONVERSATIONS ERROR] %v\n", err)
		return nil, err
	}
	fmt.Printf("[GET CONVERSATIONS SUCCESS] Found %d conversations\n", len(convs))
	for i, conv := range convs {
		fmt.Printf("  [%d] Conversation ID: %s, Participants: %d\n", i+1, conv.ID, len(conv.Participants))
	}
	return convs, nil
}

// GetMessages возвращает сообщения из чата
func (a *App) GetMessages(conversationID string) ([]*models.Message, error) {
	if a.currentUser == nil {
		return nil, fmt.Errorf("not authenticated")
	}

	return a.messengerService.GetMessages(context.Background(), a.accessToken, conversationID)
}

// SearchUsers ищет пользователей
func (a *App) SearchUsers(query string) ([]*models.User, error) {
	if a.currentUser == nil {
		return nil, fmt.Errorf("not authenticated")
	}

	return a.messengerService.SearchUsers(context.Background(), a.accessToken, query)
}
