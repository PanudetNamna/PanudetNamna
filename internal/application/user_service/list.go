package user_service

import (
	"7hunter-test/internal/domain"
	"context"
)

func (s *userService) List(ctx context.Context) ([]*domain.User, error) {
	return s.userRepo.List(ctx)
}
