package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/domain"
	"github.com/zevsus/messenger/internal/repository"
)

type ConversationUseCase struct {
	conversationRepo repository.ConversationRepository
	messageRepo      repository.MessageRepository
	userRepo         repository.UserRepository
}

func NewConversationUseCase(
	conversationRepo repository.ConversationRepository,
	messageRepo repository.MessageRepository,
	userRepo repository.UserRepository,
) *ConversationUseCase {
	return &ConversationUseCase{
		conversationRepo: conversationRepo,
		messageRepo:      messageRepo,
		userRepo:         userRepo,
	}
}

type ConversationWithDetails struct {
	Conversation *domain.Conversation
	Participants []*domain.User
	LastMessage  *domain.Message
}

func (uc *ConversationUseCase) GetUserConversations(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*ConversationWithDetails, int, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	conversations, total, err := uc.conversationRepo.GetUserConversations(ctx, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get conversations: %w", err)
	}

	result := make([]*ConversationWithDetails, 0, len(conversations))
	for _, conv := range conversations {
		// Get participants details
		participants := make([]*domain.User, 0, len(conv.Participants))
		for _, participantID := range conv.Participants {
			user, err := uc.userRepo.GetByID(ctx, participantID)
			if err != nil {
				continue
			}
			participants = append(participants, user)
		}

		// Get last message
		lastMessage, err := uc.messageRepo.GetLastMessage(ctx, conv.ID)
		if err != nil {
			lastMessage = nil
		}

		result = append(result, &ConversationWithDetails{
			Conversation: conv,
			Participants: participants,
			LastMessage:  lastMessage,
		})
	}

	return result, total, nil
}

func (uc *ConversationUseCase) GetConversation(ctx context.Context, userID, conversationID uuid.UUID) (*ConversationWithDetails, error) {
	conversation, err := uc.conversationRepo.GetByID(ctx, conversationID)
	if err != nil {
		return nil, fmt.Errorf("conversation not found: %w", err)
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
		return nil, fmt.Errorf("user is not a participant of this conversation")
	}

	// Get participants details
	participants := make([]*domain.User, 0, len(conversation.Participants))
	for _, participantID := range conversation.Participants {
		user, err := uc.userRepo.GetByID(ctx, participantID)
		if err != nil {
			continue
		}
		participants = append(participants, user)
	}

	// Get last message
	lastMessage, err := uc.messageRepo.GetLastMessage(ctx, conversationID)
	if err != nil {
		lastMessage = nil
	}

	return &ConversationWithDetails{
		Conversation: conversation,
		Participants: participants,
		LastMessage:  lastMessage,
	}, nil
}
