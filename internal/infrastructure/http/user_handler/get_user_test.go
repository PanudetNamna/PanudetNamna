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

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserHandler_GetUser(t *testing.T) {
	validID := uuid.NewString()
	validUser := &domain.User{
		ID:        validID,
		Name:      "Test User",
		Email:     "user@example.com",
		CreatedAt: time.Date(2024, 7, 1, 12, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name       string
		id         string
		setupMock  func(svc *domain_mocks.IUserService)
		wantStatus int
		wantError  bool
		wantJSON   interface{}
	}{
		{
			name: "success",
			id:   validID,
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().GetByID(mock.Anything, validID).
					Return(validUser, nil)
			},
			wantStatus: http.StatusOK,
			wantError:  false,
			wantJSON: model.UserResponse{
				ID:        validUser.ID,
				Name:      validUser.Name,
				Email:     validUser.Email,
				CreatedAt: validUser.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			},
		},
		{
			name: "error: invalid uuid",
			id:   "invalid-uuid",
			setupMock: func(svc *domain_mocks.IUserService) {
				// ไม่ควรเรียก service
			},
			wantStatus: http.StatusNotFound,
			wantError:  true,
			wantJSON: model.ErrorResponse{
				Error: "user not found",
			},
		},
		{
			name: "error: user not found",
			id:   uuid.NewString(),
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().GetByID(mock.Anything, mock.Anything).Return(nil, assert.AnError)
			},
			wantStatus: http.StatusNotFound,
			wantError:  true,
			wantJSON: model.ErrorResponse{
				Error: "user not found",
			},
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

			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.id, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetParamNames("id")
			c.SetParamValues(tt.id)

			err := h.GetUser(c)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			switch v := tt.wantJSON.(type) {
			case model.UserResponse:
				var resp model.UserResponse
				assert.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.Equal(t, v, resp)
			case model.ErrorResponse:
				var resp model.ErrorResponse
				assert.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
				assert.Equal(t, v, resp)
			}
		})
	}
}
