package user_handler_test

import (
	"7hunter-test/internal/domain/domain_mocks"
	"7hunter-test/internal/infrastructure/http/model"
	"7hunter-test/internal/infrastructure/http/user_handler"
	"7hunter-test/internal/util"
	"encoding/json"

	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserHandler_DeleteUser(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		setupMock     func(svc *domain_mocks.IUserService)
		wantStatus    int
		wantError     bool
		wantErrorResp model.ErrorResponse
	}{
		{
			name: "success - no content",
			id:   "123",
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().Delete(mock.Anything, "123").Return(nil)
			},
			wantStatus: http.StatusNoContent,
			wantError:  false,
		},
		{
			name: "user not found",
			id:   "999",
			setupMock: func(svc *domain_mocks.IUserService) {
				svc.EXPECT().Delete(mock.Anything, "999").Return(assert.AnError)
			},
			wantStatus:    http.StatusNotFound,
			wantError:     true,
			wantErrorResp: model.ErrorResponse{Error: "user not found"},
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

			req := httptest.NewRequest(http.MethodDelete, "/users/"+tt.id, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetParamNames("id")
			c.SetParamValues(tt.id)

			err := h.DeleteUser(c)
			if tt.wantError {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantStatus, rec.Code)
				var resp model.ErrorResponse
				_ = json.NewDecoder(rec.Body).Decode(&resp)
				assert.Equal(t, tt.wantErrorResp, resp)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantStatus, rec.Code)
			}
		})
	}
}
