package user_service_test

import (
	"7hunter-test/internal/application/user_service"
	"7hunter-test/internal/domain"
	"7hunter-test/internal/domain/domain_mocks"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUserService_Register(t *testing.T) {
	ctx := context.Background()
	email := "test@example.com"
	name := "Test User"
	password := "pass123"
	hashed := "hashedPw"
	fixedUUID := "fixed-uuid"
	now := time.Now()

	tests := []struct {
		name           string
		setupMocks     func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher, uuidGen *domain_mocks.UUIDGenerator, systemClock *domain_mocks.Clock)
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name: "success",
			setupMocks: func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher, uuidGen *domain_mocks.UUIDGenerator, systemClock *domain_mocks.Clock) {
				repo.EXPECT().GetByEmail(ctx, email).Return(nil, nil)
				hasher.EXPECT().HashPassword(password).Return(hashed, nil)
				uuidGen.EXPECT().NewString().Return(fixedUUID)
				systemClock.EXPECT().Now().Return(now)
				repo.EXPECT().Create(ctx, domain.User{
					ID:        fixedUUID,
					Name:      name,
					Email:     email,
					Password:  hashed,
					CreatedAt: now,
				}).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error : get by email error",
			setupMocks: func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher, uuidGen *domain_mocks.UUIDGenerator, systemClock *domain_mocks.Clock) {
				repo.EXPECT().GetByEmail(ctx, email).Return(nil, assert.AnError)
			},
			wantErr: true,
		},
		{
			name: "error : duplicate email",
			setupMocks: func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher, uuidGen *domain_mocks.UUIDGenerator, systemClock *domain_mocks.Clock) {
				repo.EXPECT().GetByEmail(ctx, email).Return(&domain.User{Email: email}, nil)
			},
			wantErr:        true,
			expectedErrMsg: "email already exists",
		},
		{
			name: "error : hash error",
			setupMocks: func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher, uuidGen *domain_mocks.UUIDGenerator, systemClock *domain_mocks.Clock) {
				repo.EXPECT().GetByEmail(ctx, email).Return(nil, nil)
				hasher.EXPECT().HashPassword(password).Return("", assert.AnError)
			},
			wantErr:        true,
			expectedErrMsg: assert.AnError.Error(),
		},

		{
			name: "error : create error",
			setupMocks: func(repo *domain_mocks.IUserRepository, hasher *domain_mocks.Hasher, uuidGen *domain_mocks.UUIDGenerator, systemClock *domain_mocks.Clock) {
				repo.EXPECT().GetByEmail(ctx, email).Return(nil, nil)
				hasher.EXPECT().HashPassword(password).Return(hashed, nil)
				uuidGen.EXPECT().NewString().Return(fixedUUID)
				systemClock.EXPECT().Now().Return(now)
				repo.EXPECT().Create(ctx, domain.User{
					ID:        fixedUUID,
					Name:      name,
					Email:     email,
					Password:  hashed,
					CreatedAt: now,
				}).Return(assert.AnError)
			},
			wantErr:        true,
			expectedErrMsg: assert.AnError.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := domain_mocks.NewIUserRepository(t)
			hasher := domain_mocks.NewHasher(t)
			uuidGen := domain_mocks.NewUUIDGenerator(t)
			systemClock := domain_mocks.NewClock(t)
			svc := user_service.NewUserService(repo, hasher, uuidGen, systemClock)

			tt.setupMocks(repo, hasher, uuidGen, systemClock)

			user, err := svc.Register(ctx, name, email, password)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tt.expectedErrMsg)
				}
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, name, user.Name)
				assert.Equal(t, email, user.Email)
				assert.Equal(t, hashed, user.Password)
				assert.Equal(t, fixedUUID, user.ID)
			}
		})
	}

}
