package user_handler

import (
	"7hunter-test/internal/infrastructure/http/model"
	"7hunter-test/internal/util"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *userHandler) Login(c echo.Context) error {
	ctx := c.Request().Context()
	var req model.LoginRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid input",
		})
	}

	user, err := h.userService.Authenticate(ctx, req.Email, req.Password)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, model.ErrorResponse{
			Error: "invalid credentials",
		})
	}

	token, _ := util.GenerateJWT(user.ID)
	resp := model.LoginResponse{Token: token}
	return c.JSON(http.StatusOK, resp)
}
