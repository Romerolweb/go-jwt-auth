package application_test

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/golang/mock/gomock"
	"github.com/solrac97gr/go-jwt-auth/internal/user/application"
	"github.com/solrac97gr/go-jwt-auth/internal/user/domain/models"
	configModels "github.com/solrac97gr/go-jwt-auth/pkg/config/domain/models"
	customErr "github.com/solrac97gr/go-jwt-auth/pkg/custom-errors"
	"github.com/solrac97gr/go-jwt-auth/pkg/mocks"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestUserApp_Login_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl) // Not directly used by Login, but part of UserApp
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	loginReq := &models.AuthRequest{
		Email:    "test@example.com",
		Password: "Password123!",
	}

	testUserID := primitive.NewObjectID()
	mockUser := &models.User{
		ID:        testUserID,
		Email:     loginReq.Email,
		CreatedAt: time.Now().Add(-24 * time.Hour), // User created yesterday
	}

	mockConfig := &configModels.Config{
		JWT: &configModels.JWT{
			Secret:    "test-secret",
			ExpiresIn: 1, // 1 day
		},
	}

	mockUserRepo.EXPECT().FindByCredentials(loginReq).Return(mockUser, nil).Times(1)
	mockConfigurator.EXPECT().GetConfig().Return(mockConfig, nil).Times(1)

	authResponse, err := userApp.Login(loginReq)

	assert.NoError(t, err)
	assert.NotNil(t, authResponse)
	assert.NotEmpty(t, authResponse.Token)

	// Validate the token (optional, but good for confidence)
	token, err := jwt.Parse(authResponse.Token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(mockConfig.JWT.Secret), nil
	})
	assert.NoError(t, err)
	assert.True(t, token.Valid)

	claims, ok := token.Claims.(jwt.MapClaims)
	assert.True(t, ok)
	assert.Equal(t, testUserID.Hex(), claims["ID"].(string)) // Assuming ID is stored as string in JWT
	assert.Equal(t, mockUser.Email, claims["email"].(string))
	assert.NotEmpty(t, claims["jti"]) // Check for JTI claim
	expFloat := claims["exp"].(float64)
	assert.WithinDuration(t, time.Now().Add(time.Hour*24), time.Unix(int64(expFloat), 0), 2*time.Minute) // Allow some leeway

}

func TestUserApp_Login_FindByCredentialsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	loginReq := &models.AuthRequest{
		Email:    "test@example.com",
		Password: "Password123!",
	}

	expectedError := customErr.ErrInvalidCredentials
	mockUserRepo.EXPECT().FindByCredentials(loginReq).Return(nil, expectedError).Times(1)
	mockLogger.EXPECT().Error("Error finding user", expectedError).Times(1)


	authResponse, err := userApp.Login(loginReq)

	assert.Error(t, err)
	assert.Nil(t, authResponse)
	assert.Equal(t, expectedError, err)
}

func TestUserApp_Login_GetConfigError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	loginReq := &models.AuthRequest{
		Email:    "test@example.com",
		Password: "Password123!",
	}
	mockUser := &models.User{ID: primitive.NewObjectID(), Email: loginReq.Email}


	expectedError := errors.New("config error")
	mockUserRepo.EXPECT().FindByCredentials(loginReq).Return(mockUser, nil).Times(1)
	mockConfigurator.EXPECT().GetConfig().Return(nil, expectedError).Times(1)
	mockLogger.EXPECT().Error("Error getting config", expectedError).Times(1)


	authResponse, err := userApp.Login(loginReq)

	assert.Error(t, err)
	assert.Nil(t, authResponse)
	assert.Equal(t, expectedError, err)
}

func TestUserApp_Login_TokenSignError(t *testing.T) {
	// This typically happens if the JWT secret is empty or invalid in some way
	// that `SignedString` can detect.
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	loginReq := &models.AuthRequest{
		Email:    "test@example.com",
		Password: "Password123!",
	}
	mockUser := &models.User{ID: primitive.NewObjectID(), Email: loginReq.Email, CreatedAt: time.Now()}

	// Simulate an empty secret, which should cause SignedString to error
	mockConfig := &configModels.Config{
		JWT: &configModels.JWT{
			Secret:    "", // Empty secret
			ExpiresIn: 1,
		},
	}

	mockUserRepo.EXPECT().FindByCredentials(loginReq).Return(mockUser, nil).Times(1)
	mockConfigurator.EXPECT().GetConfig().Return(mockConfig, nil).Times(1)
	// Note: The actual error from SignedString with an empty key might be "key is of invalid type"
	// or similar, not directly logged by app.Login but returned.

	authResponse, err := userApp.Login(loginReq)

	assert.Error(t, err) // Expect an error from token.SignedString
	assert.Nil(t, authResponse)
}
