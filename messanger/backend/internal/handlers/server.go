package handlers

import (
	"context"

	"github.com/zevsus/messenger/internal/services"
	pb "github.com/zevsus/messenger/proto"
)

// Server combines all handlers
type Server struct {
	pb.UnimplementedMessengerServiceServer
	authHandler         *AuthHandler
	userHandler         *UserHandler
	messageHandler      *MessageHandler
	conversationHandler *ConversationHandler
}

func NewServer(
	authService *services.AuthService,
	userService *services.UserService,
	messageService *services.MessageService,
	conversationService *services.ConversationService,
) *Server {
	return &Server{
		authHandler:         NewAuthHandler(authService),
		userHandler:         NewUserHandler(userService),
		messageHandler:      NewMessageHandler(messageService),
		conversationHandler: NewConversationHandler(conversationService),
	}
}

// Auth methods
func (s *Server) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.AuthResponse, error) {
	return s.authHandler.Register(ctx, req)
}

func (s *Server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.AuthResponse, error) {
	return s.authHandler.Login(ctx, req)
}

// User methods
func (s *Server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	return s.userHandler.GetUser(ctx, req)
}

func (s *Server) SearchUsers(ctx context.Context, req *pb.SearchUsersRequest) (*pb.SearchUsersResponse, error) {
	return s.userHandler.SearchUsers(ctx, req)
}

func (s *Server) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.User, error) {
	return s.userHandler.UpdateProfile(ctx, req)
}

func (s *Server) UploadAvatar(stream pb.MessengerService_UploadAvatarServer) error {
	return s.userHandler.UploadAvatar(stream)
}

// Message methods
func (s *Server) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.Message, error) {
	return s.messageHandler.SendMessage(ctx, req)
}

func (s *Server) SendFile(stream pb.MessengerService_SendFileServer) error {
	return s.messageHandler.SendFile(stream)
}

func (s *Server) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesResponse, error) {
	return s.messageHandler.GetMessages(ctx, req)
}

// Conversation methods
func (s *Server) GetConversations(ctx context.Context, req *pb.GetConversationsRequest) (*pb.GetConversationsResponse, error) {
	return s.conversationHandler.GetConversations(ctx, req)
}

func (s *Server) GetConversation(ctx context.Context, req *pb.GetConversationRequest) (*pb.Conversation, error) {
	return s.conversationHandler.GetConversation(ctx, req)
}
