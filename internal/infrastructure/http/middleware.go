package http

import (
	"7hunter-test/internal/util"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type IMiddleware interface {
	ZapLoggerAndTraceMiddleware(next echo.HandlerFunc) echo.HandlerFunc
	JWTAuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc
	LoggingMiddleware(next echo.HandlerFunc) echo.HandlerFunc
}

type middleware struct {
	utilJwt util.IUtilJwt
}

var _ IMiddleware = middleware{}

func NewMiddleware(utilJwt util.IUtilJwt) middleware {
	return middleware{
		utilJwt: utilJwt,
	}
}

func (m middleware) ZapLoggerAndTraceMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	logger, _ := zap.NewProduction()
	return func(c echo.Context) error {
		traceID := uuid.NewString()
		ctx := c.Request().Context()
		ctx = util.WithZapLogger(ctx, logger)
		ctx = util.WithTraceID(ctx, traceID)
		c.SetRequest(c.Request().WithContext(ctx))
		c.Response().Header().Set("X-Trace-ID", traceID) // optional, for client debug
		return next(c)
	}
}

func (m middleware) JWTAuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()
		logger := util.ZapLoggerFromContext(ctx)
		traceID := util.TraceIDFromContext(ctx)

		auth := c.Request().Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			logger.Warn("missing or invalid bearer token",
				zap.String("traceID", traceID),
				zap.String("path", c.Path()),
			)
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := m.utilJwt.ParseJWT(token)
		if err != nil {
			logger.Warn("invalid JWT",
				zap.String("traceID", traceID),
				zap.String("path", c.Path()),
				zap.Error(err),
			)
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		}
		c.Set("userID", claims.Subject)
		return next(c)
	}
}

func (m middleware) LoggingMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now()
		err := next(c)
		duration := time.Since(start)

		ctx := c.Request().Context()
		logger := util.ZapLoggerFromContext(ctx)
		traceID := util.TraceIDFromContext(ctx)

		logger.Info("http request",
			zap.String("traceID", traceID),
			zap.String("method", c.Request().Method),
			zap.String("path", c.Path()),
			zap.Duration("duration", duration),
			zap.Int("status", c.Response().Status),
		)
		return err
	}
}
