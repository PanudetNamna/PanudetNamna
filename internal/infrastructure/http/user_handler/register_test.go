package user_handler_test

import (
	"7hunter-test/internal/domain"
	"7hunter-test/internal/domain/domain_mocks"
	"7hunter-test/internal/infrastructure/http/model"
	"7hunter-test/internal/infrastructure/http/user_handler"
	"7hunter-test/internal/util"

	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserHandler_Register(t *testing.T) {
	now := time.Date(2024, 7, 1, 12, 0, 0, 0, time.UTC)
	mockUser := &domain.User{
		ID:        "user-id",
		Name:      "User",
		Email:     "user@example.com",
		CreatedAt: now,
	}

	tests := []struct {
		name       string
		reqBody    model.RegisterRequest
		setupMock  func(svc *domain_mocks.IUserService)
		wantStatus int
		wantJSON   interface{}
	}{
		{
			name: "success",
			reqBody: model.RegisterRequest{
				Name:     "User",
				Email:    "user@example.com",
				Password: "password123",
			},
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().Register(mock.Anything, "User", "user@example.com", "password123").Return(mockUser, nil)
			},
			wantStatus: http.StatusCreated,
			wantJSON: model.RegisterResponse{
				ID:        mockUser.ID,
				Name:      mockUser.Name,
				Email:     mockUser.Email,
				CreatedAt: now.Format("2006-01-02T15:04:05Z07:00"),
			},
		},
		{
			name:       "invalid input",
			reqBody:    model.RegisterRequest{}, // missing all fields
			setupMock:  nil,                     // ไม่ต้อง mock service เพราะ bind ว่าง
			wantStatus: http.StatusBadRequest,
			wantJSON:   model.ErrorResponse{Error: "invalid input"},
		},
		{
			name: "register error",
			reqBody: model.RegisterRequest{
				Name:     "User",
				Email:    "user@example.com",
				Password: "password123",
			},
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().Register(mock.Anything, "User", "user@example.com", "password123").Return(nil, assert.AnError)
			},
			wantStatus: http.StatusBadRequest,
			wantJSON:   model.ErrorResponse{Error: assert.AnError.Error()},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.Binder = util.NewEchoBinder()
			e.Validator = util.NewValidator()
			svc := domain_mocks.NewIUserService(t)
			if tt.setupMock != nil {
				tt.setupMock(svc)
			}
			utilJwt := util.NewUtilJwt([]byte("test-secret"))
			h := user_handler.NewUserHandler(svc, utilJwt)

			body, _ := json.Marshal(tt.reqBody)
			req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := h.Register(c)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			switch v := tt.wantJSON.(type) {
			case model.RegisterResponse:
				var got model.RegisterResponse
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
