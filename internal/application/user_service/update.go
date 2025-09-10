package user_service

import (
	"context"
)

func (s *userService) Update(ctx context.Context, id string, name, email string) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	user.Name = name
	user.Email = email
	return s.userRepo.Update(ctx, *user)
}
