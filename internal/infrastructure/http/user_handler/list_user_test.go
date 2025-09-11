package user_handler_test

import (
	"7hunter-test/internal/domain"
	"7hunter-test/internal/domain/domain_mocks"
	"7hunter-test/internal/infrastructure/http/model"
	"7hunter-test/internal/infrastructure/http/user_handler"
	"7hunter-test/internal/util"

	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserHandler_ListUsers(t *testing.T) {
	mockUsers := []*domain.User{
		{
			ID:        "1",
			Name:      "Alice",
			Email:     "alice@example.com",
			CreatedAt: time.Date(2024, 7, 1, 12, 0, 0, 0, time.UTC),
		},
		{
			ID:        "2",
			Name:      "Bob",
			Email:     "bob@example.com",
			CreatedAt: time.Date(2024, 7, 2, 14, 0, 0, 0, time.UTC),
		},
	}

	wantResp := []model.UserResponse{
		{
			ID:        "1",
			Name:      "Alice",
			Email:     "alice@example.com",
			CreatedAt: "2024-07-01T12:00:00Z",
		},
		{
			ID:        "2",
			Name:      "Bob",
			Email:     "bob@example.com",
			CreatedAt: "2024-07-02T14:00:00Z",
		},
	}

	tests := []struct {
		name       string
		setupMock  func(svc *domain_mocks.IUserService)
		wantStatus int
		wantJSON   interface{}
	}{
		{
			name: "success",
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().List(mock.Anything).Return(mockUsers, nil)
			},
			wantStatus: http.StatusOK,
			wantJSON:   wantResp,
		},
		{
			name: "error",
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().List(mock.Anything).Return(nil, assert.AnError)
			},
			wantStatus: http.StatusInternalServerError,
			wantJSON:   model.ErrorResponse{Error: assert.AnError.Error()},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			svc := domain_mocks.NewIUserService(t)
			if tt.setupMock != nil {
				tt.setupMock(svc)
			}
			utilJwt := util.NewUtilJwt([]byte("test-secret"))
			h := user_handler.NewUserHandler(svc, utilJwt)

			req := httptest.NewRequest(http.MethodGet, "/users", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := h.ListUsers(c)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			switch v := tt.wantJSON.(type) {
			case []model.UserResponse:
				var got []model.UserResponse
				assert.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
				assert.Equal(t, v, got)
			case model.ErrorResponse:
				var got model.ErrorResponse
				assert.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
				assert.Equal(t, v, got)
			}
		})
	}
}
