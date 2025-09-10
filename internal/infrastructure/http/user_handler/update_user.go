package user_handler

import (
	"7hunter-test/internal/infrastructure/http/model"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *userHandler) UpdateUser(c echo.Context) error {
	ctx := c.Request().Context()
	id := c.Param("id")
	var req model.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid input",
		})
	}
	err := h.userService.Update(ctx, id, req.Name, req.Email)
	if err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, "success")
}
