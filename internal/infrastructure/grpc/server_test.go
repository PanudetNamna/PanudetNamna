package grpc_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"7hunter-test/internal/domain"
	"7hunter-test/internal/domain/domain_mocks"
	"7hunter-test/internal/infrastructure/grpc"
	"7hunter-test/internal/pb/7hunter-test/pb"

	"github.com/stretchr/testify/assert"
)

func TestUserGRPCServer_CreateUser(t *testing.T) {
	ctx := context.Background()
	fixedTime := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)
	expectedUser := &domain.User{
		ID:        "1",
		Name:      "Test",
		Email:     "test@example.com",
		CreatedAt: fixedTime,
	}

	tests := []struct {
		name           string
		setupMock      func(svc *domain_mocks.IUserService)
		req            *pb.CreateUserRequest
		wantResp       *pb.CreateUserResponse
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name: "success",
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().
					Register(ctx, "Test", "test@example.com", "pw").
					Return(expectedUser, nil)
			},
			req: &pb.CreateUserRequest{
				Name:     "Test",
				Email:    "test@example.com",
				Password: "pw",
			},
			wantResp: &pb.CreateUserResponse{
				User: &pb.User{
					Id:        "1",
					Name:      "Test",
					Email:     "test@example.com",
					CreatedAt: fixedTime.Format("2006-01-02T15:04:05Z07:00"),
				},
			},
			wantErr: false,
		},
		{
			name: "error",
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().
					Register(ctx, "Test", "test@example.com", "pw").
					Return(nil, errors.New("register error"))
			},
			req: &pb.CreateUserRequest{
				Name:     "Test",
				Email:    "test@example.com",
				Password: "pw",
			},
			wantResp:       nil,
			wantErr:        true,
			expectedErrMsg: "register error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := domain_mocks.NewIUserService(t)
			server := grpc.NewUserGRPCServer(svc)
			tc.setupMock(svc)

			resp, err := server.CreateUser(ctx, tc.req)
			if tc.wantErr {
				assert.Error(t, err)
				if tc.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tc.expectedErrMsg)
				}
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.wantResp, resp)
			}
		})
	}
}

func TestUserGRPCServer_GetUser(t *testing.T) {
	ctx := context.Background()
	fixedTime := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)
	expectedUser := &domain.User{
		ID:        "1",
		Name:      "Test",
		Email:     "test@example.com",
		CreatedAt: fixedTime,
	}
	tests := []struct {
		name           string
		setupMock      func(svc *domain_mocks.IUserService)
		req            *pb.GetUserRequest
		wantResp       *pb.GetUserResponse
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name: "success",
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().
					GetByID(ctx, "1").
					Return(expectedUser, nil)
			},
			req: &pb.GetUserRequest{Id: "1"},
			wantResp: &pb.GetUserResponse{
				User: &pb.User{
					Id:        "1",
					Name:      "Test",
					Email:     "test@example.com",
					CreatedAt: fixedTime.Format("2006-01-02T15:04:05Z07:00"),
				},
			},
			wantErr: false,
		},
		{
			name: "error",
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().
					GetByID(ctx, "1").
					Return(nil, errors.New("not found"))
			},
			req:            &pb.GetUserRequest{Id: "1"},
			wantResp:       nil,
			wantErr:        true,
			expectedErrMsg: "not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := domain_mocks.NewIUserService(t)
			server := grpc.NewUserGRPCServer(svc)
			tc.setupMock(svc)

			resp, err := server.GetUser(ctx, tc.req)
			if tc.wantErr {
				assert.Error(t, err)
				if tc.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tc.expectedErrMsg)
				}
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.wantResp, resp)
			}
		})
	}
}
