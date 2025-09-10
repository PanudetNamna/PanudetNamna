package user_service

import (
	"7hunter-test/internal/domain"
	"context"
)

func (s *userService) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, id)
}
