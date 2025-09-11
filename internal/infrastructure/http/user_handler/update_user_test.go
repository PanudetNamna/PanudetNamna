package user_handler_test

import (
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

func TestUserHandler_UpdateUser(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		reqBody    model.UpdateUserRequest
		setupMock  func(svc *domain_mocks.IUserService)
		wantStatus int
		wantJSON   interface{}
	}{
		{
			name: "success",
			id:   "user-id",
			reqBody: model.UpdateUserRequest{
				Name:  "New Name",
				Email: "new@email.com",
			},
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().Update(mock.Anything, "user-id", "New Name", "new@email.com").Return(nil)
			},
			wantStatus: http.StatusOK,
			wantJSON:   "success",
		},
		{
			name: "invalid input",
			id:   "user-id",
			reqBody: model.UpdateUserRequest{
				Email: "e-fail",
			},
			setupMock:  nil,
			wantStatus: http.StatusBadRequest,
			wantJSON:   model.ErrorResponse{Error: "invalid input"},
		},
		{
			name: "service error",
			id:   "user-id",
			reqBody: model.UpdateUserRequest{
				Name:  "Test",
				Email: "err@email.com",
			},
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().Update(mock.Anything, "user-id", "Test", "err@email.com").Return(assert.AnError)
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
			req := httptest.NewRequest(http.MethodPut, "/users/"+tt.id, bytes.NewBuffer(body))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetParamNames("id")
			c.SetParamValues(tt.id)

			err := h.UpdateUser(c)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			switch v := tt.wantJSON.(type) {
			case string:
				var got string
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
