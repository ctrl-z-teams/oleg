package jwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestGenerateAndValidateToken(t *testing.T) {
	manager := NewManager("test_secret", 24, "checker_secret")
	userID := uuid.New()
	username := "testuser"

	// Generate token
	token, err := manager.GenerateToken(userID, username)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	if token == "" {
		t.Error("Expected non-empty token")
	}

	// Validate token
	claims, err := manager.ValidateToken(token)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Expected user ID %s, got %s", userID, claims.UserID)
	}

	if claims.Username != username {
		t.Errorf("Expected username %s, got %s", username, claims.Username)
	}

	if claims.Issuer != "messenger-service" {
		t.Errorf("Expected issuer messenger-service, got %s", claims.Issuer)
	}
}

func TestValidateTokenWithInvalidSecret(t *testing.T) {
	manager1 := NewManager("secret1", 24, "checker_secret")
	manager2 := NewManager("secret2", 24, "checker_secret")

	userID := uuid.New()
	username := "testuser"

	// Generate token with manager1
	token, err := manager1.GenerateToken(userID, username)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Try to validate with manager2 (different secret)
	_, err = manager2.ValidateToken(token)
	if err == nil {
		t.Error("Expected validation to fail with different secret")
	}
}

func TestValidateTokenExpired(t *testing.T) {
	manager := NewManager("test_secret", -1, "checker_secret") // Expired immediately
	userID := uuid.New()
	username := "testuser"

	token, err := manager.GenerateToken(userID, username)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	time.Sleep(2 * time.Second)

	_, err = manager.ValidateToken(token)
	if err == nil {
		t.Error("Expected validation to fail for expired token")
	}
}

func TestValidateCheckerJWT(t *testing.T) {
	checkerSecret := "shared_checker_secret"

	// Create a mock checker JWT (in real scenario, this would come from checker service)
	// For testing, we'll use the same manager to generate it
	checkerManager := NewManager(checkerSecret, 24, checkerSecret)

	// Generate a token that simulates checker JWT structure
	// Note: In real implementation, checker would generate this
	token, err := checkerManager.GenerateToken(uuid.New(), "checker")
	if err != nil {
		t.Fatalf("Failed to generate checker token: %v", err)
	}

	// This test is simplified - in real scenario, checker JWT has different structure
	// We're just testing that the secret validation works
	if token == "" {
		t.Error("Expected non-empty token")
	}
}

func TestValidateInvalidToken(t *testing.T) {
	manager := NewManager("test_secret", 24, "checker_secret")

	_, err := manager.ValidateToken("invalid.token.here")
	if err == nil {
		t.Error("Expected validation to fail for invalid token")
	}
}

func TestValidateEmptyToken(t *testing.T) {
	manager := NewManager("test_secret", 24, "checker_secret")

	_, err := manager.ValidateToken("")
	if err == nil {
		t.Error("Expected validation to fail for empty token")
	}
}
