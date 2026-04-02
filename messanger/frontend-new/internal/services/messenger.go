package services

import (
	"context"
	"fmt"
	"frontend-new/internal/grpc"
	"frontend-new/internal/models"
	pb "frontend-new/proto"
)

type MessengerService struct {
	backendClient *grpc.BackendClient
	checkerClient *grpc.CheckerClient
}

func NewMessengerService(backendClient *grpc.BackendClient, checkerClient *grpc.CheckerClient) *MessengerService {
	return &MessengerService{
		backendClient: backendClient,
		checkerClient: checkerClient,
	}
}

func (s *MessengerService) SendMessage(ctx context.Context, token, senderID, recipientID, text string) (*models.Message, error) {
	// Шаг 1: Проверка через checker
	signedToken, comment, status, err := s.checkerClient.CheckMessage(ctx, token, senderID, recipientID, text)
	if err != nil {
		return nil, fmt.Errorf("checker error: %w", err)
	}

	// Шаг 2: Проверка статуса валидации
	if status != pb.ValidationStatus_VALIDATION_SUCCESS {
		return nil, &models.ValidationError{Comment: comment}
	}

	// Шаг 3: Отправка на backend с подписанным JWT
	msg, err := s.backendClient.SendMessage(ctx, token, recipientID, text, signedToken)
	if err != nil {
		return nil, fmt.Errorf("backend error: %w", err)
	}

	msg.CheckerComment = comment
	return msg, nil
}

func (s *MessengerService) GetConversations(ctx context.Context, token string) ([]*models.Conversation, error) {
	return s.backendClient.GetConversations(ctx, token, 50, 0)
}

func (s *MessengerService) GetMessages(ctx context.Context, token, conversationID string) ([]*models.Message, error) {
	return s.backendClient.GetMessages(ctx, token, conversationID, 100)
}

func (s *MessengerService) SearchUsers(ctx context.Context, token, query string) ([]*models.User, error) {
	return s.backendClient.SearchUsers(ctx, token, query, 20)
}
