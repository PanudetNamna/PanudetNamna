package user_handler

import (
	"7hunter-test/internal/domain"

	"github.com/labstack/echo/v4"
)

type IUserHandler interface {
	Login(c echo.Context) error
	Register(c echo.Context) error
	GetUser(c echo.Context) error
	ListUsers(c echo.Context) error
	UpdateUser(c echo.Context) error
	DeleteUser(c echo.Context) error
}

type userHandler struct {
	userService domain.IUserService
}

var _ IUserHandler = new(userHandler)

func NewUserHandler(userService domain.IUserService) *userHandler {
	return &userHandler{userService: userService}
}
