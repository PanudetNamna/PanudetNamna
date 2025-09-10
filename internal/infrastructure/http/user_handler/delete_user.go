package user_handler

import (
	"7hunter-test/internal/infrastructure/http/model"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *userHandler) DeleteUser(c echo.Context) error {
	ctx := c.Request().Context()
	id := c.Param("id")
	if err := h.userService.Delete(ctx, id); err != nil {
		return c.JSON(http.StatusNotFound, model.ErrorResponse{
			Error: "user not found",
		})
	}
	return c.NoContent(http.StatusNoContent)
}
