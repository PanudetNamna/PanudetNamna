package application

import (
	"7hunter-test/internal/domain"
)

type userService struct {
	userRepo domain.IUserRepository
}

var _ domain.IUserService = new(userService)

func NewUserService(userRepo domain.IUserRepository) *userService {
	return &userService{userRepo: userRepo}
}
