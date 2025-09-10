package http

import (
	user_handler "7hunter-test/internal/infrastructure/http/user_handler"
	"7hunter-test/internal/util"

	"github.com/labstack/echo/v4"
)

func NewRouter(userHandler user_handler.IUserHandler) *echo.Echo {
	e := echo.New()
	e.Validator = util.NewValidator()
	e.Binder = util.NewEchoBinder()
	e.Use(LoggingMiddleware)

	e.POST("/register", userHandler.Register)
	e.POST("/login", userHandler.Login)

	user := e.Group("/users", JWTAuthMiddleware)
	user.GET("", userHandler.ListUsers)
	user.GET("/:id", userHandler.GetUser)
	user.PUT("/:id", userHandler.UpdateUser)
	user.DELETE("/:id", userHandler.DeleteUser)

	return e
}
