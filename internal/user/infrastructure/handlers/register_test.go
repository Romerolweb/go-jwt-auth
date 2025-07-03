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

func TestUserHdl_Register(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserApp := mocks.NewMockUserApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl) // Using NoOp logger or basic mock for handler tests

	userHandler := handlers.NewUserHdl(mockUserApp, mockLogger)

	app := fiber.New()
	app.Post("/register", userHandler.Register)

	t.Run("Success", func(t *testing.T) {
		registerReq := models.RegisterRequest{
			Email:                "test@example.com",
			Password:             "Password123!",
			PasswordConfirmation: "Password123!",
		}
		body, _ := json.Marshal(registerReq)

		mockUserApp.EXPECT().Create(&registerReq).Return(nil).Times(1)

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var responseBody map[string]string
		err = json.NewDecoder(resp.Body).Decode(&responseBody)
		assert.NoError(t, err)
		assert.Equal(t, "User created successfully", responseBody["message"])
	})

	t.Run("BadRequestBody", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")

		mockLogger.EXPECT().Error("invalid character 'i' looking for beginning of value").Times(1) // Fiber's body parser error

		resp, err := app.Test(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		// Optionally check error message in response body
	})

	t.Run("PasswordMismatch", func(t *testing.T) {
		registerReq := models.RegisterRequest{
			Email:                "test@example.com",
			Password:             "Password123!",
			PasswordConfirmation: "WrongPassword!",
		}
		body, _ := json.Marshal(registerReq)

		// Expect app.Create to be called and return ErrPasswordConfirmation
		mockUserApp.EXPECT().Create(&registerReq).Return(customErr.ErrPasswordConfirmation).Times(1)
		mockLogger.EXPECT().Error("Error creating user in handler", gomock.Any()).Times(1)


		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		var responseBody map[string]string
		err = json.NewDecoder(resp.Body).Decode(&responseBody)
		assert.NoError(t, err)
		assert.Equal(t, customErr.ErrPasswordConfirmation.Error(), responseBody["error"])
	})

	t.Run("PasswordHashingError", func(t *testing.T) {
		registerReq := models.RegisterRequest{
			Email:                "test@example.com",
			Password:             "Password123!",
			PasswordConfirmation: "Password123!",
		}
		body, _ := json.Marshal(registerReq)

		mockUserApp.EXPECT().Create(&registerReq).Return(customErr.ErrPasswordHashing).Times(1)
		mockLogger.EXPECT().Error("Error creating user in handler", gomock.Any()).Times(1)

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		var responseBody map[string]string
		err = json.NewDecoder(resp.Body).Decode(&responseBody)
		assert.NoError(t, err)
		assert.Equal(t, "Failed to process registration due to an internal error.", responseBody["error"])
	})


	t.Run("UnexpectedErrorFromApp", func(t *testing.T) {
		registerReq := models.RegisterRequest{
			Email:                "test@example.com",
			Password:             "Password123!",
			PasswordConfirmation: "Password123!",
		}
		body, _ := json.Marshal(registerReq)

		unexpectedErr := errors.New("some random app error")
		mockUserApp.EXPECT().Create(&registerReq).Return(unexpectedErr).Times(1)
		mockLogger.EXPECT().Error("Error creating user in handler", gomock.Any()).Times(1)


		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		var responseBody map[string]string
		err = json.NewDecoder(resp.Body).Decode(&responseBody)
		assert.NoError(t, err)
		assert.Equal(t, "An unexpected error occurred during registration.", responseBody["error"])
	})
}
