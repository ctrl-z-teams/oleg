package domain

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewConversation(t *testing.T) {
	participant1 := uuid.New()
	participant2 := uuid.New()

	conversation := NewConversation(participant1, participant2)

	if conversation.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}

	if len(conversation.Participants) != 2 {
		t.Errorf("Expected 2 participants, got %d", len(conversation.Participants))
	}

	if conversation.Participants[0] != participant1 {
		t.Errorf("Expected first participant %s, got %s", participant1, conversation.Participants[0])
	}

	if conversation.Participants[1] != participant2 {
		t.Errorf("Expected second participant %s, got %s", participant2, conversation.Participants[1])
	}

	if conversation.CreatedAt.IsZero() {
		t.Error("Expected non-zero CreatedAt")
	}

	if conversation.UpdatedAt.IsZero() {
		t.Error("Expected non-zero UpdatedAt")
	}
}
