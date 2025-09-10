package user_service_test

import (
	"context"
	"testing"

	"7hunter-test/internal/application/user_service"
	"7hunter-test/internal/domain"
	"7hunter-test/internal/domain/domain_mocks"

	"github.com/stretchr/testify/assert"
)

func TestUserService_List(t *testing.T) {
	ctx := context.Background()
	mockUsers := []*domain.User{
		{ID: "1", Name: "User1", Email: "user1@example.com"},
		{ID: "2", Name: "User2", Email: "user2@example.com"},
	}

	tests := []struct {
		name           string
		setupMocks     func(repo *domain_mocks.IUserRepository)
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name: "success",
			setupMocks: func(repo *domain_mocks.IUserRepository) {
				repo.EXPECT().List(ctx).Return(mockUsers, nil)
			},
			wantErr: false,
		},
		{
			name: "error: repo error",
			setupMocks: func(repo *domain_mocks.IUserRepository) {
				repo.EXPECT().List(ctx).Return(nil, assert.AnError)
			},
			wantErr:        true,
			expectedErrMsg: assert.AnError.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := domain_mocks.NewIUserRepository(t)
			svc := user_service.NewUserService(repo, nil, nil, nil)

			tt.setupMocks(repo)

			users, err := svc.List(ctx)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tt.expectedErrMsg)
				}
				assert.Nil(t, users)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, users)
				assert.Equal(t, mockUsers, users)
			}
		})
	}
}
