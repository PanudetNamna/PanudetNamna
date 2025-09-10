package user_handler

import (
	"7hunter-test/internal/infrastructure/http/model"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *userHandler) Register(c echo.Context) error {
	ctx := c.Request().Context()
	var req model.RegisterRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid input",
		})
	}

	user, err := h.userService.Register(ctx, req.Name, req.Email, req.Password)
	if err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: err.Error(),
		})
	}

	resp := model.RegisterResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	return c.JSON(http.StatusCreated, resp)
}
