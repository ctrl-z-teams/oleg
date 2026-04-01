package grpc

import (
	"context"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/delivery/grpc/middleware"
	"github.com/zevsus/messenger/internal/usecase"
	pb "github.com/zevsus/messenger/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ConversationHandler struct {
	pb.UnimplementedMessengerServiceServer
	conversationUseCase *usecase.ConversationUseCase
}

func NewConversationHandler(conversationUseCase *usecase.ConversationUseCase) *ConversationHandler {
	return &ConversationHandler{conversationUseCase: conversationUseCase}
}

func (h *ConversationHandler) GetConversations(ctx context.Context, req *pb.GetConversationsRequest) (*pb.GetConversationsResponse, error) {
	userID, err := middleware.GetUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	limit := int(req.Limit)
	if limit <= 0 {
		limit = 20
	}

	offset := int(req.Offset)
	if offset < 0 {
		offset = 0
	}

	conversations, total, err := h.conversationUseCase.GetUserConversations(ctx, userID, limit, offset)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	pbConversations := make([]*pb.Conversation, 0, len(conversations))
	for _, conv := range conversations {
		pbParticipants := make([]*pb.User, 0, len(conv.Participants))
		for _, user := range conv.Participants {
			pbParticipants = append(pbParticipants, &pb.User{
				Id:          user.ID.String(),
				Username:    user.Username,
				Email:       user.Email,
				DisplayName: user.DisplayName,
				Bio:         user.Bio,
				AvatarUrl:   user.AvatarURL,
				CreatedAt:   user.CreatedAt.Unix(),
			})
		}

		var lastMessage *pb.Message
		if conv.LastMessage != nil {
			lastMessage = &pb.Message{
				Id:             conv.LastMessage.ID.String(),
				ConversationId: conv.LastMessage.ConversationID.String(),
				SenderId:       conv.LastMessage.SenderID.String(),
				ContentType:    string(conv.LastMessage.ContentType),
				TextContent:    conv.LastMessage.TextContent,
				FileName:       conv.LastMessage.FileName,
				FileUrl:        conv.LastMessage.FileURL,
				FileSize:       conv.LastMessage.FileSize,
				CheckerComment: conv.LastMessage.CheckerComment,
				CreatedAt:      conv.LastMessage.CreatedAt.Unix(),
			}
		}

		pbConversations = append(pbConversations, &pb.Conversation{
			Id:           conv.Conversation.ID.String(),
			Participants: pbParticipants,
			LastMessage:  lastMessage,
			CreatedAt:    conv.Conversation.CreatedAt.Unix(),
			UpdatedAt:    conv.Conversation.UpdatedAt.Unix(),
		})
	}

	return &pb.GetConversationsResponse{
		Conversations: pbConversations,
		Total:         int32(total),
	}, nil
}

func (h *ConversationHandler) GetConversation(ctx context.Context, req *pb.GetConversationRequest) (*pb.Conversation, error) {
	userID, err := middleware.GetUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	conversationID, err := uuid.Parse(req.ConversationId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid conversation ID")
	}

	conv, err := h.conversationUseCase.GetConversation(ctx, userID, conversationID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	pbParticipants := make([]*pb.User, 0, len(conv.Participants))
	for _, user := range conv.Participants {
		pbParticipants = append(pbParticipants, &pb.User{
			Id:          user.ID.String(),
			Username:    user.Username,
			Email:       user.Email,
			DisplayName: user.DisplayName,
			Bio:         user.Bio,
			AvatarUrl:   user.AvatarURL,
			CreatedAt:   user.CreatedAt.Unix(),
		})
	}

	var lastMessage *pb.Message
	if conv.LastMessage != nil {
		lastMessage = &pb.Message{
			Id:             conv.LastMessage.ID.String(),
			ConversationId: conv.LastMessage.ConversationID.String(),
			SenderId:       conv.LastMessage.SenderID.String(),
			ContentType:    string(conv.LastMessage.ContentType),
			TextContent:    conv.LastMessage.TextContent,
			FileName:       conv.LastMessage.FileName,
			FileUrl:        conv.LastMessage.FileURL,
			FileSize:       conv.LastMessage.FileSize,
			CheckerComment: conv.LastMessage.CheckerComment,
			CreatedAt:      conv.LastMessage.CreatedAt.Unix(),
		}
	}

	return &pb.Conversation{
		Id:           conv.Conversation.ID.String(),
		Participants: pbParticipants,
		LastMessage:  lastMessage,
		CreatedAt:    conv.Conversation.CreatedAt.Unix(),
		UpdatedAt:    conv.Conversation.UpdatedAt.Unix(),
	}, nil
}
