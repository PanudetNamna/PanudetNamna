package application

import (
	"7hunter-test/internal/domain"
	"7hunter-test/internal/util"
	"context"
	"errors"
)

func (s *userService) Authenticate(ctx context.Context, email, password string) (*domain.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if !util.CheckPasswordHash(password, user.Password) {
		err := errors.New("invalid credentials")
		return nil, err
	}

	return user, nil
}
