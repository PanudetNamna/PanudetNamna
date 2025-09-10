package user_service_test

import (
	"context"
	"testing"

	"7hunter-test/internal/application/user_service"
	"7hunter-test/internal/domain"
	"7hunter-test/internal/domain/domain_mocks"

	"github.com/stretchr/testify/assert"
)

func TestUserService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := "test-id"
	expectedUser := &domain.User{
		ID:    id,
		Name:  "Test Name",
		Email: "test@example.com",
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
				repo.EXPECT().GetByID(ctx, id).Return(expectedUser, nil)
			},
			wantErr: false,
		},
		{
			name: "error: repo error",
			setupMocks: func(repo *domain_mocks.IUserRepository) {
				repo.EXPECT().GetByID(ctx, id).Return(nil, assert.AnError)
			},
			wantErr:        true,
			expectedErrMsg: assert.AnError.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := domain_mocks.NewIUserRepository(t)
			svc := user_service.NewUserService(repo, nil, nil, nil) // inject nil for unused deps

			tt.setupMocks(repo)

			got, err := svc.GetByID(ctx, id)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tt.expectedErrMsg)
				}
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, got)
				assert.Equal(t, expectedUser, got)
			}
		})
	}
}
