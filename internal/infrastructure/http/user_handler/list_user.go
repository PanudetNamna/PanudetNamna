package user_handler

import (
	"7hunter-test/internal/infrastructure/http/model"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *userHandler) ListUsers(c echo.Context) error {
	ctx := c.Request().Context()
	users, err := h.userService.List(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error: err.Error(),
		})
	}
	resp := make([]model.UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, model.UserResponse{
			ID:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	return c.JSON(http.StatusOK, resp)
}
