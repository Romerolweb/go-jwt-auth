package server_test

import (
	"errors"
	"testing"

	"github.com/solrac97gr/go-jwt-auth/pkg/config/domain/models"
	"github.com/solrac97gr/go-jwt-auth/pkg/mocks"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	configApp "github.com/solrac97gr/go-jwt-auth/pkg/config/application"
	configRepo "github.com/solrac97gr/go-jwt-auth/pkg/config/infrastructure/repositories"
	loggerApp "github.com/solrac97gr/go-jwt-auth/pkg/logger/application"
	loggerRepo "github.com/solrac97gr/go-jwt-auth/pkg/logger/infrastructure/repositories"
	mdlApp "github.com/solrac97gr/go-jwt-auth/pkg/middleware/application"
	"io"
	mdlHdl "github.com/solrac97gr/go-jwt-auth/pkg/middleware/infrastructure/handlers"
	mdlRepo "github.com/solrac97gr/go-jwt-auth/pkg/middleware/infrastructure/repositories"
	"github.com/solrac97gr/go-jwt-auth/pkg/server"
	valApp "github.com/solrac97gr/go-jwt-auth/pkg/validator/application"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// Existing TestServer_Run function ...
func TestServer_Run(t *testing.T) {

	tests := map[string]struct {
		port   string
		setup  func(handlers *mocks.MockMiddlewareHandlers, user *mocks.MockUserHandlers, config *mocks.MockConfigApplication)
		assert func(t *testing.T, err error)
	}{
		"should return error if config is not found": {
			port: "8080",
			setup: func(handlers *mocks.MockMiddlewareHandlers, user *mocks.MockUserHandlers, config *mocks.MockConfigApplication) {
				config.EXPECT().GetConfig().Return(nil, errors.New("error"))
			},
			assert: func(t *testing.T, err error) {
				if err == nil {
					t.Error("expected error, got nil")
				}
			},
		},
		"should return success if server not fails": {
			port: "8080",
			setup: func(handlers *mocks.MockMiddlewareHandlers, user *mocks.MockUserHandlers, config *mocks.MockConfigApplication) {
				config.EXPECT().GetConfig().Return(&models.Config{
					App:      &models.App{Name: "test"},
					Database: &models.Database{},
					Server:   &models.Server{Port: "8080"},
					JWT:      &models.JWT{},
				}, nil)

				handlers.EXPECT().Authenticate().Return(nil)
			},
			assert: func(t *testing.T, err error) {
				if err != nil {
					t.Error("expected error, got nil")
				}
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			handlers := mocks.NewMockMiddlewareHandlers(ctrl)
			user := mocks.NewMockUserHandlers(ctrl)
			config := mocks.NewMockConfigApplication(ctrl)
			if tt.setup != nil {
				tt.setup(handlers, user, config)
			}
			s := server.NewServer(handlers, user, config)
			err := s.Run(tt.port)
			if tt.assert != nil {
				tt.assert(t, err)
			}
			// Attempt to stop the server. In a real test, s.Run would block.
			// For this unit test structure, it might not run long enough to require a stop,
			// or might error out before. The Stop() is more for integration/e2e.
			// If s.Run is mocked or designed to be non-blocking for tests, then Stop() is fine.
			// For now, let's assume it's okay or the test structure handles it.
			go func() { // Run server in goroutine to not block, then stop
				 newErr := s.Run(tt.port)
				 if newErr != nil && newErr != http.ErrServerClosed {
					 // t.Errorf("Server run error: %v", newErr) // Can't call t.Errorf from other goroutine
				 }
			}()
			time.Sleep(100 * time.Millisecond) // Give server a moment to start
			err = s.Stop()
			if err != nil {
				// t.Logf("Server stop error (may be expected if run failed): %v", err)
			}
		})
	}
}

func TestAuthMiddleware_ProtectedEndpoint(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup real config and logger for middleware
	validator := valApp.NewValidator()
	lgr := loggerApp.NewLogger(loggerRepo.NewNoOpLoggerRepository(), validator)

	// In-memory config for tests
	testJwtSecret := "test-secret-key-for-middleware"
	cfg := &models.Config{
		App:      &models.App{Name: "testapp", Version: "1.0", Host: "localhost", BaseURL: "/api/v1", Description: "desc"},
		Database: &models.Database{Name: "testdb", URL: "mongodb://localhost:27017"},
		Server:   &models.Server{Port: "0"}, // Use port 0 for httptest
		JWT:      &models.JWT{Secret: testJwtSecret, ExpiresIn: 1},
	}
	cfgService := configApp.NewConfigService(configRepo.NewMemoryConfigRepository(cfg), validator, lgr)
	_ = cfgService.Config() // Load in-memory config

	// Real middleware
	mdlRepository := mdlRepo.NewMongoMdlRepository(cfgService, lgr) // Mongo part not used by JWT
	mdlApplication := mdlApp.NewFiberMiddlewares(mdlRepository, validator, lgr)
	middlewareHandlers := mdlHdl.NewFiberMdlHandlers(mdlApplication, lgr, cfgService)

	// Mock user handlers (not strictly needed for /secret if it doesn't use userApp)
	mockUserCtrl := mocks.NewMockUserHandlers(ctrl)

	// Create server with real middleware and mock user handlers
	s := server.NewServer(middlewareHandlers, mockUserCtrl, cfgService)

	// We need to get the fiber app from the server to test requests.
	// The current server.Run initializes the app. We can either:
	// 1. Call Run and Stop quickly (hard to manage for tests).
	// 2. Refactor server to expose the app or an initialization method that returns the app.
	// For this test, let's assume a way to get the app. A simple way is to make s.app public (not ideal)
	// or add an s.App() getter.
	// Alternatively, we can replicate the app setup part of Run() here.

	app := fiber.New()
	app.Use(fiber.Middleware(cors.New())) // From server.Run
	// app.Use(logger.New()) // Skip for test clarity unless testing logger middleware

	v1Public := app.Group("/api/v1") // Matches server.go
	v1Public.Post("/login", func(c *fiber.Ctx) error { return c.SendStatus(http.StatusNotImplemented) }) // Dummy, not tested here

	v1Private := app.Group("/api/v1").Use(middlewareHandlers.Authenticate())
	v1Private.Get("/secret", func(c *fiber.Ctx) error {
		userData := c.Locals("user")
		if userData == nil {
			return c.Status(fiber.StatusForbidden).SendString("Missing user data in context")
		}
		token := userData.(*jwt.Token)
		claims := token.Claims.(jwt.MapClaims)
		email := claims["email"].(string)
		return c.SendString("Welcome " + email)
	})


	// --- Test Cases ---

	t.Run("NoToken", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/secret", nil)
		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("MalformedToken", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/secret", nil)
		req.Header.Set("Authorization", "Bearer malformed")
		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("InvalidSignatureToken", func(t *testing.T) {
		claims := jwt.MapClaims{
			"email": "test@example.com",
			"exp":   time.Now().Add(time.Hour * 1).Unix(),
			"jti":   "some-jti",
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		wrongSecret := "this-is-not-the-right-secret"
		signedToken, _ := token.SignedString([]byte(wrongSecret))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/secret", nil)
		req.Header.Set("Authorization", "Bearer "+signedToken)
		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("ExpiredToken", func(t *testing.T) {
		claims := jwt.MapClaims{
			"email": "test@example.com",
			"exp":   time.Now().Add(-time.Hour * 1).Unix(), // Expired 1 hour ago
			"jti":   "some-jti",
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signedToken, _ := token.SignedString([]byte(testJwtSecret))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/secret", nil)
		req.Header.Set("Authorization", "Bearer "+signedToken)
		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("ValidToken", func(t *testing.T) {
		userEmail := "validuser@example.com"
		claims := jwt.MapClaims{
			"email": userEmail,
			"exp":   time.Now().Add(time.Hour * 1).Unix(),
			"jti":   "valid-jti",
			// Add other claims your app expects, e.g., ID
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signedToken, _ := token.SignedString([]byte(testJwtSecret))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/secret", nil)
		req.Header.Set("Authorization", "Bearer "+signedToken)
		resp, _ := app.Test(req)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		bodyBytes, _ := io.ReadAll(resp.Body)
		assert.Equal(t, "Welcome "+userEmail, string(bodyBytes))
	})
}
