package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zevsus/messenger/internal/models"
	"github.com/zevsus/messenger/internal/store"
)

type UserService struct {
	userStore *store.UserStore
}

func NewUserService(userStore *store.UserStore) *UserService {
	return &UserService{userStore: userStore}
}

func (s *UserService) GetUser(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	return s.userStore.GetByID(ctx, userID)
}

func (s *UserService) SearchUsers(ctx context.Context, query string, limit int) ([]*models.User, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.userStore.Search(ctx, query, limit)
}

func (s *UserService) UpdateProfile(ctx context.Context, userID uuid.UUID, displayName, bio string) (*models.User, error) {
	user, err := s.userStore.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.DisplayName = displayName
	user.Bio = bio
	user.UpdatedAt = time.Now()

	if err := s.userStore.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) UpdateAvatar(ctx context.Context, userID uuid.UUID, avatarURL string) (*models.User, error) {
	user, err := s.userStore.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.AvatarURL = avatarURL
	user.UpdatedAt = time.Now()

	if err := s.userStore.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
