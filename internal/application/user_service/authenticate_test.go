package user_service_test

import (
	"7hunter-test/internal/application/user_service"
	"7hunter-test/internal/domain"
	"7hunter-test/internal/domain/domain_mocks"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUserService_Authenticate(t *testing.T) {
	ctx := context.Background()
	email := "test@example.com"
	password := "pass123"
	hashed := "hashedPw"

	tests := []struct {
		name           string
		setupMocks     func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher)
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name: "success",
			setupMocks: func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher) {
				repo.EXPECT().GetByEmail(ctx, email).Return(&domain.User{Email: email, Password: hashed}, nil)
				hasher.EXPECT().CheckPasswordHash(password, hashed).Return(true)
			},
			wantErr: false,
		},
		{
			name: "error: get by email error",
			setupMocks: func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher) {
				repo.EXPECT().GetByEmail(ctx, email).Return(nil, assert.AnError)
			},
			wantErr:        true,
			expectedErrMsg: assert.AnError.Error(),
		},
		{
			name: "error: invalid credentials",
			setupMocks: func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher) {
				repo.EXPECT().GetByEmail(ctx, email).Return(&domain.User{Email: email, Password: hashed}, nil)
				hasher.EXPECT().CheckPasswordHash(password, hashed).Return(false)
			},
			wantErr:        true,
			expectedErrMsg: "invalid credentials",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := domain_mocks.NewIUserRepository(t)
			hasher := domain_mocks.NewHasher(t)
			svc := user_service.NewUserService(repo, hasher, nil, nil)

			tt.setupMocks(repo, hasher)

			user, err := svc.Authenticate(ctx, email, password)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tt.expectedErrMsg)
				}
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, email, user.Email)
				assert.Equal(t, hashed, user.Password)
			}
		})
	}
}
