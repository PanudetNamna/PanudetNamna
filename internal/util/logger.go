package util

import (
	"context"

	"go.uber.org/zap"
)

type ctxZapLoggerKey struct{}
type ctxTraceIDKey struct{}

func WithZapLogger(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxZapLoggerKey{}, logger)
}

func ZapLoggerFromContext(ctx context.Context) *zap.Logger {
	l, ok := ctx.Value(ctxZapLoggerKey{}).(*zap.Logger)
	if !ok || l == nil {
		logger, _ := zap.NewProduction()
		return logger
	}
	return l
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, ctxTraceIDKey{}, traceID)
}

func TraceIDFromContext(ctx context.Context) string {
	traceID, ok := ctx.Value(ctxTraceIDKey{}).(string)
	if !ok {
		return ""
	}
	return traceID
}

// Logging Helper
func ZapError(ctx context.Context, msg string, fields ...zap.Field) {
	logger := ZapLoggerFromContext(ctx)
	traceID := TraceIDFromContext(ctx)
	allFields := append([]zap.Field{zap.String("traceID", traceID)}, fields...)
	logger.Error(msg, allFields...)
}
func ZapInfo(ctx context.Context, msg string, fields ...zap.Field) {
	logger := ZapLoggerFromContext(ctx)
	traceID := TraceIDFromContext(ctx)
	allFields := append([]zap.Field{zap.String("traceID", traceID)}, fields...)
	logger.Info(msg, allFields...)
}
