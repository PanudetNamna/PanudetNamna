package user_service_test

import (
	"context"
	"testing"

	"7hunter-test/internal/application/user_service"
	"7hunter-test/internal/domain"
	"7hunter-test/internal/domain/domain_mocks"

	"github.com/stretchr/testify/assert"
)

func TestUserService_Update(t *testing.T) {
	ctx := context.Background()
	id := "test-id"
	oldUser := &domain.User{
		ID:    id,
		Name:  "Old Name",
		Email: "old@example.com",
	}
	newName := "New Name"
	newEmail := "new@example.com"

	tests := []struct {
		name           string
		setupMocks     func(repo *domain_mocks.IUserRepository)
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name: "success",
			setupMocks: func(repo *domain_mocks.IUserRepository) {
				repo.EXPECT().GetByID(ctx, id).Return(oldUser, nil)
				updatedUser := *oldUser
				updatedUser.Name = newName
				updatedUser.Email = newEmail
				repo.EXPECT().Update(ctx, updatedUser).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error: get by id repo error",
			setupMocks: func(repo *domain_mocks.IUserRepository) {
				repo.EXPECT().GetByID(ctx, id).Return(nil, assert.AnError)
			},
			wantErr:        true,
			expectedErrMsg: assert.AnError.Error(),
		},
		{
			name: "error: update repo error",
			setupMocks: func(repo *domain_mocks.IUserRepository) {
				repo.EXPECT().GetByID(ctx, id).Return(oldUser, nil)
				updatedUser := *oldUser
				updatedUser.Name = newName
				updatedUser.Email = newEmail
				repo.EXPECT().Update(ctx, updatedUser).Return(assert.AnError)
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

			err := svc.Update(ctx, id, newName, newEmail)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tt.expectedErrMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
