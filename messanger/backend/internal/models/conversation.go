package models

import (
	"time"

	"github.com/google/uuid"
)

type Conversation struct {
	ID           uuid.UUID
	Participants []uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ConversationWithDetails struct {
	Conversation *Conversation
	Participants []*User
	LastMessage  *Message
}
