package http

import (
	user_handler "7hunter-test/internal/infrastructure/http/user_handler"
	"7hunter-test/internal/util"

	"github.com/labstack/echo/v4"
)

func NewRouter(userHandler user_handler.IUserHandler, middleware IMiddleware) *echo.Echo {
	e := echo.New()
	e.Binder = util.NewEchoBinder()
	e.Validator = util.NewValidator()
	e.Use(middleware.LoggingMiddleware)

	e.POST("/register", userHandler.Register)
	e.POST("/login", userHandler.Login)

	user := e.Group("/users", middleware.JWTAuthMiddleware)
	user.GET("", userHandler.ListUsers)
	user.GET("/:id", userHandler.GetUser)
	user.PUT("/:id", userHandler.UpdateUser)
	user.DELETE("/:id", userHandler.DeleteUser)

	return e
}
