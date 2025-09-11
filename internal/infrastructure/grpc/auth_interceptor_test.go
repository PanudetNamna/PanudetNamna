package grpc_test

import (
	"context"
	"errors"
	"testing"

	server "7hunter-test/internal/infrastructure/grpc"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestAuthInterceptor(t *testing.T) {
	type tokenCheckerFunc func(token string) error

	tests := []struct {
		name           string
		ctx            context.Context
		tokenChecker   tokenCheckerFunc
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name: "success: valid Bearer token",
			ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs(
				"authorization", "Bearer valid-token",
			)),
			tokenChecker: func(token string) error {
				if token != "valid-token" {
					return errors.New("invalid token")
				}
				return nil
			},
			wantErr: false,
		},
		{
			name: "success: valid raw token",
			ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs(
				"authorization", "valid-token",
			)),
			tokenChecker: func(token string) error {
				if token != "valid-token" {
					return errors.New("invalid token")
				}
				return nil
			},
			wantErr: false,
		},
		{
			name: "error: missing metadata",
			ctx:  context.Background(),
			tokenChecker: func(token string) error {
				return nil
			},
			wantErr:        true,
			expectedErrMsg: "missing metadata",
		},
		{
			name: "error: missing authorization token",
			ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs(
				"not-authorization", "any",
			)),
			tokenChecker: func(token string) error {
				return nil
			},
			wantErr:        true,
			expectedErrMsg: "missing authorization token",
		},
		{
			name: "error: invalid token",
			ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs(
				"authorization", "Bearer invalid",
			)),
			tokenChecker: func(token string) error {
				return errors.New("token fail")
			},
			wantErr:        true,
			expectedErrMsg: "token fail",
		},
	}

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "ok", nil
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			interceptor := server.AuthInterceptor(tc.tokenChecker)
			resp, err := interceptor(tc.ctx, nil, &grpc.UnaryServerInfo{}, handler)

			if tc.wantErr {
				assert.Error(t, err)
				if tc.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tc.expectedErrMsg)
				}
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "ok", resp)
			}
		})
	}
}
