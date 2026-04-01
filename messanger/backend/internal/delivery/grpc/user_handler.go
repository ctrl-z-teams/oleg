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

type UserHandler struct {
	pb.UnimplementedMessengerServiceServer
	userUseCase *usecase.UserUseCase
}

func NewUserHandler(userUseCase *usecase.UserUseCase) *UserHandler {
	return &UserHandler{userUseCase: userUseCase}
}

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}

	user, err := h.userUseCase.GetUser(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &pb.User{
		Id:          user.ID.String(),
		Username:    user.Username,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Bio:         user.Bio,
		AvatarUrl:   user.AvatarURL,
		CreatedAt:   user.CreatedAt.Unix(),
	}, nil
}

func (h *UserHandler) SearchUsers(ctx context.Context, req *pb.SearchUsersRequest) (*pb.SearchUsersResponse, error) {
	if req.Query == "" {
		return nil, status.Error(codes.InvalidArgument, "query is required")
	}

	limit := int(req.Limit)
	if limit <= 0 {
		limit = 20
	}

	users, err := h.userUseCase.SearchUsers(ctx, req.Query, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	pbUsers := make([]*pb.User, 0, len(users))
	for _, user := range users {
		pbUsers = append(pbUsers, &pb.User{
			Id:          user.ID.String(),
			Username:    user.Username,
			Email:       user.Email,
			DisplayName: user.DisplayName,
			Bio:         user.Bio,
			AvatarUrl:   user.AvatarURL,
			CreatedAt:   user.CreatedAt.Unix(),
		})
	}

	return &pb.SearchUsersResponse{Users: pbUsers}, nil
}

func (h *UserHandler) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.User, error) {
	userID, err := middleware.GetUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	user, err := h.userUseCase.UpdateProfile(ctx, userID, req.DisplayName, req.Bio)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.User{
		Id:          user.ID.String(),
		Username:    user.Username,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Bio:         user.Bio,
		AvatarUrl:   user.AvatarURL,
		CreatedAt:   user.CreatedAt.Unix(),
	}, nil
}

func (h *UserHandler) UploadAvatar(stream pb.MessengerService_UploadAvatarServer) error {
	// This will be implemented with file storage integration
	return status.Error(codes.Unimplemented, "not implemented yet")
}
