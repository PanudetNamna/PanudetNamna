package user_handler

import (
	"7hunter-test/internal/infrastructure/http/model"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *userHandler) GetUser(c echo.Context) error {
	ctx := c.Request().Context()

	id := c.Param("id")
	userID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, model.ErrorResponse{
			Error: "user not found",
		})
	}

	user, err := h.userService.GetByID(ctx, userID.String())
	if err != nil {
		return c.JSON(http.StatusNotFound, model.ErrorResponse{
			Error: "user not found",
		})
	}

	resp := model.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	return c.JSON(http.StatusOK, resp)
}
