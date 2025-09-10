package user_service_test

import (
	"context"
	"testing"

	"7hunter-test/internal/application/user_service"
	"7hunter-test/internal/domain/domain_mocks"

	"github.com/stretchr/testify/assert"
)

func TestUserService_Delete(t *testing.T) {
	ctx := context.Background()
	id := "test-id"

	tests := []struct {
		name           string
		setupMocks     func(repo *domain_mocks.IUserRepository)
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name: "success",
			setupMocks: func(repo *domain_mocks.IUserRepository) {
				repo.EXPECT().Delete(ctx, id).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error: repo error",
			setupMocks: func(repo *domain_mocks.IUserRepository) {
				repo.EXPECT().Delete(ctx, id).Return(assert.AnError)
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

			err := svc.Delete(ctx, id)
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
