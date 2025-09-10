package grpc

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func AuthInterceptor(tokenChecker func(token string) error) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, errors.New("missing metadata")
		}

		var token string
		if vals := md["authorization"]; len(vals) > 0 {
			token = vals[0]
		}
		if token == "" {
			return nil, errors.New("missing authorization token")
		}

		if strings.HasPrefix(token, "Bearer ") {
			token = strings.TrimPrefix(token, "Bearer ")
		}

		if err := tokenChecker(token); err != nil {
			return nil, err
		}

		return handler(ctx, req)
	}
}
