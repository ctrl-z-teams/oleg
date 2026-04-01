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

type MessageHandler struct {
	pb.UnimplementedMessengerServiceServer
	messageUseCase *usecase.MessageUseCase
}

func NewMessageHandler(messageUseCase *usecase.MessageUseCase) *MessageHandler {
	return &MessageHandler{messageUseCase: messageUseCase}
}

func (h *MessageHandler) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.Message, error) {
	userID, err := middleware.GetUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	recipientID, err := uuid.Parse(req.RecipientId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid recipient ID")
	}

	if req.TextContent == "" {
		return nil, status.Error(codes.InvalidArgument, "text content is required")
	}

	if req.CheckerJwt == "" {
		return nil, status.Error(codes.InvalidArgument, "checker JWT is required")
	}

	message, err := h.messageUseCase.SendTextMessage(ctx, userID, recipientID, req.TextContent, req.CheckerJwt)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.Message{
		Id:             message.ID.String(),
		ConversationId: message.ConversationID.String(),
		SenderId:       message.SenderID.String(),
		ContentType:    string(message.ContentType),
		TextContent:    message.TextContent,
		FileName:       message.FileName,
		FileUrl:        message.FileURL,
		FileSize:       message.FileSize,
		CheckerComment: message.CheckerComment,
		CreatedAt:      message.CreatedAt.Unix(),
	}, nil
}

func (h *MessageHandler) SendFile(stream pb.MessengerService_SendFileServer) error {
	// This will be implemented with file storage integration
	return status.Error(codes.Unimplemented, "not implemented yet")
}

func (h *MessageHandler) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesResponse, error) {
	userID, err := middleware.GetUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	conversationID, err := uuid.Parse(req.ConversationId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid conversation ID")
	}

	limit := int(req.Limit)
	if limit <= 0 {
		limit = 50
	}

	messages, hasMore, err := h.messageUseCase.GetMessages(ctx, userID, conversationID, limit, req.BeforeTimestamp)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	pbMessages := make([]*pb.Message, 0, len(messages))
	for _, msg := range messages {
		pbMessages = append(pbMessages, &pb.Message{
			Id:             msg.ID.String(),
			ConversationId: msg.ConversationID.String(),
			SenderId:       msg.SenderID.String(),
			ContentType:    string(msg.ContentType),
			TextContent:    msg.TextContent,
			FileName:       msg.FileName,
			FileUrl:        msg.FileURL,
			FileSize:       msg.FileSize,
			CheckerComment: msg.CheckerComment,
			CreatedAt:      msg.CreatedAt.Unix(),
		})
	}

	return &pb.GetMessagesResponse{
		Messages: pbMessages,
		HasMore:  hasMore,
	}, nil
}
