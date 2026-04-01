package domain

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewUser(t *testing.T) {
	username := "testuser"
	email := "test@example.com"
	passwordHash := "hashedpassword"

	user := NewUser(username, email, passwordHash)

	if user.Username != username {
		t.Errorf("Expected username %s, got %s", username, user.Username)
	}

	if user.Email != email {
		t.Errorf("Expected email %s, got %s", email, user.Email)
	}

	if user.PasswordHash != passwordHash {
		t.Errorf("Expected password hash %s, got %s", passwordHash, user.PasswordHash)
	}

	if user.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}

	if user.CreatedAt.IsZero() {
		t.Error("Expected non-zero CreatedAt")
	}

	if user.UpdatedAt.IsZero() {
		t.Error("Expected non-zero UpdatedAt")
	}
}
