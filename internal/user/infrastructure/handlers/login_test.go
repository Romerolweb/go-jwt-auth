package handlers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	"github.com/solrac97gr/go-jwt-auth/internal/user/domain/models"
	"github.com/solrac97gr/go-jwt-auth/internal/user/infrastructure/handlers"
	customErr "github.com/solrac97gr/go-jwt-auth/pkg/custom-errors"
	"github.com/solrac97gr/go-jwt-auth/pkg/mocks"
	"github.com/stretchr/testify/assert"
)

func TestUserHdl_Login(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserApp := mocks.NewMockUserApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)

	userHandler := handlers.NewUserHdl(mockUserApp, mockLogger)

	app := fiber.New()
	app.Post("/login", userHandler.Login)

	t.Run("Success", func(t *testing.T) {
		loginReq := models.AuthRequest{
			Email:    "test@example.com",
			Password: "Password123!",
		}
		body, _ := json.Marshal(loginReq)

		expectedToken := "some.jwt.token"
		mockAuthResponse := &models.AuthResponse{Token: expectedToken}
		mockUserApp.EXPECT().Login(&loginReq).Return(mockAuthResponse, nil).Times(1)

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var responseBody models.AuthResponse
		err = json.NewDecoder(resp.Body).Decode(&responseBody)
		assert.NoError(t, err)
		assert.Equal(t, expectedToken, responseBody.Token)
	})

	t.Run("BadRequestBody", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		mockLogger.EXPECT().Error("invalid character 'i' looking for beginning of value").Times(1)


		resp, err := app.Test(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("InvalidCredentials", func(t *testing.T) {
		loginReq := models.AuthRequest{
			Email:    "test@example.com",
			Password: "WrongPassword123!",
		}
		body, _ := json.Marshal(loginReq)

		mockUserApp.EXPECT().Login(&loginReq).Return(nil, customErr.ErrInvalidCredentials).Times(1)
		mockLogger.EXPECT().Error("Error during login in handler", gomock.Any()).Times(1)

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		var responseBody map[string]string
		err = json.NewDecoder(resp.Body).Decode(&responseBody)
		assert.NoError(t, err)
		assert.Equal(t, customErr.ErrInvalidCredentials.Error(), responseBody["error"])
	})

	t.Run("UnexpectedErrorFromApp", func(t *testing.T) {
		loginReq := models.AuthRequest{
			Email:    "test@example.com",
			Password: "Password123!",
		}
		body, _ := json.Marshal(loginReq)

		unexpectedErr := errors.New("some random app error")
		mockUserApp.EXPECT().Login(&loginReq).Return(nil, unexpectedErr).Times(1)
		mockLogger.EXPECT().Error("Error during login in handler", gomock.Any()).Times(1)

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		var responseBody map[string]string
		err = json.NewDecoder(resp.Body).Decode(&responseBody)
		assert.NoError(t, err)
		assert.Equal(t, "An unexpected error occurred during login.", responseBody["error"])
	})
}
