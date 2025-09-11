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

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserHandler_Login(t *testing.T) {
	validUser := &domain.User{
		ID:    "user-id",
		Email: "user@example.com",
		Name:  "User",
	}

	utilJwt := util.NewUtilJwt([]byte("test-secret"))
	jwtToken, _ := utilJwt.GenerateJWT(validUser.ID)

	tests := []struct {
		name       string
		reqBody    interface{}
		setupMock  func(svc *domain_mocks.IUserService)
		wantStatus int
		wantJSON   interface{}
	}{
		{
			name: "success",
			reqBody: model.LoginRequest{
				Email:    "user@example.com",
				Password: "pass123",
			},
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().Authenticate(mock.Anything, "user@example.com", "pass123").Return(validUser, nil)
			},
			wantStatus: http.StatusOK,
			wantJSON:   model.LoginResponse{Token: jwtToken},
		},
		{
			name:       "bad request: validate fail (empty field)",
			reqBody:    model.LoginRequest{}, // will fail on validate
			setupMock:  nil,                  // ไม่ต้อง mock Authenticate เพราะ validate fail ก่อน
			wantStatus: http.StatusBadRequest,
			wantJSON:   model.ErrorResponse{Error: "invalid input"},
		},
		{
			name:       "bad request: bind fail (type error)",
			reqBody:    map[string]interface{}{"email": 123}, // email ไม่ใช่ string
			setupMock:  nil,                                  // bind จะ error ก่อน validate
			wantStatus: http.StatusBadRequest,
			wantJSON:   model.ErrorResponse{Error: "invalid input"},
		},
		{
			name: "unauthorized: invalid credentials",
			reqBody: model.LoginRequest{
				Email:    "user@example.com",
				Password: "wrongpass",
			},
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().Authenticate(mock.Anything, "user@example.com", "wrongpass").Return(nil, assert.AnError)
			},
			wantStatus: http.StatusUnauthorized,
			wantJSON:   model.ErrorResponse{Error: "invalid credentials"},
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
			h := user_handler.NewUserHandler(svc, utilJwt)

			body, _ := json.Marshal(tt.reqBody)
			req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			err := h.Login(c)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			switch v := tt.wantJSON.(type) {
			case model.LoginResponse:
				var got model.LoginResponse
				assert.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
				assert.NotEmpty(t, got.Token)
			case model.ErrorResponse:
				var got model.ErrorResponse
				assert.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
				assert.Equal(t, v, got)
			}
		})
	}
}
