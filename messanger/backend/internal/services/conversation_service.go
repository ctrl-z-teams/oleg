package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/models"
	"github.com/zevsus/messenger/internal/store"
)

type ConversationService struct {
	conversationStore *store.ConversationStore
	messageStore      *store.MessageStore
	userStore         *store.UserStore
}

func NewConversationService(
	conversationStore *store.ConversationStore,
	messageStore *store.MessageStore,
	userStore *store.UserStore,
) *ConversationService {
	return &ConversationService{
		conversationStore: conversationStore,
		messageStore:      messageStore,
		userStore:         userStore,
	}
}

func (s *ConversationService) GetUserConversations(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.ConversationWithDetails, int, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	conversations, total, err := s.conversationStore.GetUserConversations(ctx, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	result := make([]*models.ConversationWithDetails, 0, len(conversations))
	for _, conv := range conversations {
		// Get participants details
		participants := make([]*models.User, 0, len(conv.Participants))
		for _, participantID := range conv.Participants {
			user, err := s.userStore.GetByID(ctx, participantID)
			if err != nil {
				continue
			}
			participants = append(participants, user)
		}

		// Get last message
		lastMessage, err := s.messageStore.GetLastMessage(ctx, conv.ID)
		if err != nil {
			lastMessage = nil
		}

		result = append(result, &models.ConversationWithDetails{
			Conversation: conv,
			Participants: participants,
			LastMessage:  lastMessage,
		})
	}

	return result, total, nil
}

func (s *ConversationService) GetConversation(ctx context.Context, userID, conversationID uuid.UUID) (*models.ConversationWithDetails, error) {
	conversation, err := s.conversationStore.GetByID(ctx, conversationID)
	if err != nil {
		return nil, err
	}

	// Verify user is participant
	isParticipant := false
	for _, participantID := range conversation.Participants {
		if participantID == userID {
			isParticipant = true
			break
		}
	}

	if !isParticipant {
		return nil, models.ErrUnauthorized
	}

	// Get participants details
	participants := make([]*models.User, 0, len(conversation.Participants))
	for _, participantID := range conversation.Participants {
		user, err := s.userStore.GetByID(ctx, participantID)
		if err != nil {
			continue
		}
		participants = append(participants, user)
	}

	// Get last message
	lastMessage, err := s.messageStore.GetLastMessage(ctx, conversationID)
	if err != nil {
		lastMessage = nil
	}

	return &models.ConversationWithDetails{
		Conversation: conversation,
		Participants: participants,
		LastMessage:  lastMessage,
	}, nil
}
