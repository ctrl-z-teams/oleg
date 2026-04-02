package models

// User представляет пользователя
type User struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Bio         string `json:"bio"`
	AvatarURL   string `json:"avatarUrl"`
	CreatedAt   int64  `json:"createdAt"`
}

// Message представляет сообщение
type Message struct {
	ID              string `json:"id"`
	ConversationID  string `json:"conversationId"`
	SenderID        string `json:"senderId"`
	ContentType     string `json:"contentType"`
	TextContent     string `json:"textContent"`
	FileName        string `json:"fileName"`
	FileURL         string `json:"fileUrl"`
	FileSize        int64  `json:"fileSize"`
	CheckerComment  string `json:"checkerComment"`
	CreatedAt       int64  `json:"createdAt"`
	ValidationError bool   `json:"validationError"`
}

// Conversation представляет чат
type Conversation struct {
	ID           string   `json:"id"`
	Participants []*User  `json:"participants"`
	LastMessage  *Message `json:"lastMessage"`
	CreatedAt    int64    `json:"createdAt"`
	UpdatedAt    int64    `json:"updatedAt"`
}

// AuthResponse ответ авторизации
type AuthResponse struct {
	AccessToken string `json:"accessToken"`
	User        *User  `json:"user"`
}

// ValidationError ошибка валидации от checker
type ValidationError struct {
	Comment string
}

func (e *ValidationError) Error() string {
	return e.Comment
}
