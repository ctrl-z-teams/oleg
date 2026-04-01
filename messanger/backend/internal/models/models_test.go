package models

import (
	"testing"

	"github.com/google/uuid"
)

func TestContentType(t *testing.T) {
	if ContentTypeText != "text" {
		t.Errorf("Expected ContentTypeText to be 'text', got %s", ContentTypeText)
	}

	if ContentTypeFile != "file" {
		t.Errorf("Expected ContentTypeFile to be 'file', got %s", ContentTypeFile)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"UserNotFound", ErrUserNotFound, "user not found"},
		{"UserAlreadyExists", ErrUserAlreadyExists, "user already exists"},
		{"InvalidCredentials", ErrInvalidCredentials, "invalid credentials"},
		{"ConversationNotFound", ErrConversationNotFound, "conversation not found"},
		{"MessageNotFound", ErrMessageNotFound, "message not found"},
		{"Unauthorized", ErrUnauthorized, "unauthorized"},
		{"InvalidCheckerJWT", ErrInvalidCheckerJWT, "invalid checker JWT"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.want {
				t.Errorf("Expected error message %s, got %s", tt.want, tt.err.Error())
			}
		})
	}
}

func TestUserModel(t *testing.T) {
	user := &User{
		ID:       uuid.New(),
		Username: "testuser",
		Email:    "test@example.com",
	}

	if user.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}

	if user.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got %s", user.Username)
	}

	if user.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got %s", user.Email)
	}
}

func TestMessageModel(t *testing.T) {
	message := &Message{
		ID:          uuid.New(),
		ContentType: ContentTypeText,
		TextContent: "Hello",
	}

	if message.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}

	if message.ContentType != ContentTypeText {
		t.Errorf("Expected content type 'text', got %s", message.ContentType)
	}

	if message.TextContent != "Hello" {
		t.Errorf("Expected text content 'Hello', got %s", message.TextContent)
	}
}

func TestConversationModel(t *testing.T) {
	user1 := uuid.New()
	user2 := uuid.New()

	conversation := &Conversation{
		ID:           uuid.New(),
		Participants: []uuid.UUID{user1, user2},
	}

	if conversation.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}

	if len(conversation.Participants) != 2 {
		t.Errorf("Expected 2 participants, got %d", len(conversation.Participants))
	}

	if conversation.Participants[0] != user1 {
		t.Error("First participant mismatch")
	}

	if conversation.Participants[1] != user2 {
		t.Error("Second participant mismatch")
	}
}

func TestConversationWithDetails(t *testing.T) {
	conv := &Conversation{
		ID: uuid.New(),
	}

	user := &User{
		ID:       uuid.New(),
		Username: "testuser",
	}

	message := &Message{
		ID:          uuid.New(),
		TextContent: "Last message",
	}

	details := &ConversationWithDetails{
		Conversation: conv,
		Participants: []*User{user},
		LastMessage:  message,
	}

	if details.Conversation.ID != conv.ID {
		t.Error("Conversation ID mismatch")
	}

	if len(details.Participants) != 1 {
		t.Errorf("Expected 1 participant, got %d", len(details.Participants))
	}

	if details.LastMessage.TextContent != "Last message" {
		t.Errorf("Expected last message 'Last message', got %s", details.LastMessage.TextContent)
	}
}
