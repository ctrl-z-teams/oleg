package domain

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewTextMessage(t *testing.T) {
	conversationID := uuid.New()
	senderID := uuid.New()
	text := "Hello, world!"
	checkerJWT := "jwt_token"
	checkerComment := "Message validated"

	message := NewTextMessage(conversationID, senderID, text, checkerJWT, checkerComment)

	if message.ConversationID != conversationID {
		t.Errorf("Expected conversation ID %s, got %s", conversationID, message.ConversationID)
	}

	if message.SenderID != senderID {
		t.Errorf("Expected sender ID %s, got %s", senderID, message.SenderID)
	}

	if message.ContentType != ContentTypeText {
		t.Errorf("Expected content type %s, got %s", ContentTypeText, message.ContentType)
	}

	if message.TextContent != text {
		t.Errorf("Expected text content %s, got %s", text, message.TextContent)
	}

	if message.CheckerJWT != checkerJWT {
		t.Errorf("Expected checker JWT %s, got %s", checkerJWT, message.CheckerJWT)
	}

	if message.CheckerComment != checkerComment {
		t.Errorf("Expected checker comment %s, got %s", checkerComment, message.CheckerComment)
	}

	if message.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}

	if message.CreatedAt.IsZero() {
		t.Error("Expected non-zero CreatedAt")
	}
}

func TestNewFileMessage(t *testing.T) {
	conversationID := uuid.New()
	senderID := uuid.New()
	fileName := "document.pdf"
	fileURL := "/files/abc123.pdf"
	fileSize := int64(1024)
	checkerJWT := "jwt_token"
	checkerComment := "File validated"

	message := NewFileMessage(conversationID, senderID, fileName, fileURL, fileSize, checkerJWT, checkerComment)

	if message.ConversationID != conversationID {
		t.Errorf("Expected conversation ID %s, got %s", conversationID, message.ConversationID)
	}

	if message.SenderID != senderID {
		t.Errorf("Expected sender ID %s, got %s", senderID, message.SenderID)
	}

	if message.ContentType != ContentTypeFile {
		t.Errorf("Expected content type %s, got %s", ContentTypeFile, message.ContentType)
	}

	if message.FileName != fileName {
		t.Errorf("Expected file name %s, got %s", fileName, message.FileName)
	}

	if message.FileURL != fileURL {
		t.Errorf("Expected file URL %s, got %s", fileURL, message.FileURL)
	}

	if message.FileSize != fileSize {
		t.Errorf("Expected file size %d, got %d", fileSize, message.FileSize)
	}

	if message.CheckerJWT != checkerJWT {
		t.Errorf("Expected checker JWT %s, got %s", checkerJWT, message.CheckerJWT)
	}

	if message.CheckerComment != checkerComment {
		t.Errorf("Expected checker comment %s, got %s", checkerComment, message.CheckerComment)
	}

	if message.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}

	if message.CreatedAt.IsZero() {
		t.Error("Expected non-zero CreatedAt")
	}
}
