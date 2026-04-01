package domain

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

func NewConversation(participant1, participant2 uuid.UUID) *Conversation {
	now := time.Now()
	return &Conversation{
		ID:           uuid.New(),
		Participants: []uuid.UUID{participant1, participant2},
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}
