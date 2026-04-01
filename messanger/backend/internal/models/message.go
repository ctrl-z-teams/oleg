package models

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
