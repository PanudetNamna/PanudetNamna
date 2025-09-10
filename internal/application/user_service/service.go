package user_service

import (
	"7hunter-test/internal/domain"
)

type userService struct {
	userRepo      domain.IUserRepository
	hasher        domain.Hasher
	uuidGenerator domain.UUIDGenerator
	systemClock   domain.Clock
}

var _ domain.IUserService = new(userService)

func NewUserService(userRepo domain.IUserRepository, hasher domain.Hasher, uuidGenerator domain.UUIDGenerator, systemClock domain.Clock) *userService {
	return &userService{
		userRepo:      userRepo,
		hasher:        hasher,
		uuidGenerator: uuidGenerator,
		systemClock:   systemClock,
	}
}
