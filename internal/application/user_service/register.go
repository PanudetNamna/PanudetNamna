package application

import (
	"7hunter-test/internal/domain"
	"7hunter-test/internal/util"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userService) Register(ctx context.Context, name, email, password string) (*domain.User, error) {
	userInfo, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if userInfo != nil {
		return nil, errors.New("email already exists")
	}

	hashed, err := util.HashPassword(password)
	if err != nil {
		util.ZapError(ctx, "service register hash error", zap.Error(err))
		return nil, err
	}

	user := &domain.User{
		ID:        uuid.NewString(),
		Name:      name,
		Email:     email,
		Password:  hashed,
		CreatedAt: time.Now(),
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
