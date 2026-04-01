package domain

import (
	"time"

	"github.com/google/uuid"
)

type ContentType string

const (
	ContentTypeText ContentType = "text"
	ContentTypeFile ContentType = "file"
)

type Message struct {
	ID             uuid.UUID
	ConversationID uuid.UUID
	SenderID       uuid.UUID
	ContentType    ContentType
	TextContent    string
	FileName       string
	FileURL        string
	FileSize       int64
	CheckerJWT     string
	CheckerComment string
	CreatedAt      time.Time
}

func NewTextMessage(conversationID, senderID uuid.UUID, text, checkerJWT, checkerComment string) *Message {
	return &Message{
		ID:             uuid.New(),
		ConversationID: conversationID,
		SenderID:       senderID,
		ContentType:    ContentTypeText,
		TextContent:    text,
		CheckerJWT:     checkerJWT,
		CheckerComment: checkerComment,
		CreatedAt:      time.Now(),
	}
}

func NewFileMessage(conversationID, senderID uuid.UUID, fileName, fileURL string, fileSize int64, checkerJWT, checkerComment string) *Message {
	return &Message{
		ID:             uuid.New(),
		ConversationID: conversationID,
		SenderID:       senderID,
		ContentType:    ContentTypeFile,
		FileName:       fileName,
		FileURL:        fileURL,
		FileSize:       fileSize,
		CheckerJWT:     checkerJWT,
		CheckerComment: checkerComment,
		CreatedAt:      time.Now(),
	}
}
