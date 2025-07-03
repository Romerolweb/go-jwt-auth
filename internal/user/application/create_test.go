package application_test

import (
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/solrac97gr/go-jwt-auth/internal/user/application"
	"github.com/solrac97gr/go-jwt-auth/internal/user/domain/models"
	customErr "github.com/solrac97gr/go-jwt-auth/pkg/custom-errors"
	"github.com/solrac97gr/go-jwt-auth/pkg/mocks" // Assuming mocks are generated here
	"golang.org/x/crypto/bcrypt"
	"github.com/stretchr/testify/assert"
)

func TestUserApp_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	registerReq := &models.RegisterRequest{
		Email:                "test@example.com",
		Password:             "Password123!",
		PasswordConfirmation: "Password123!",
	}

	var capturedUser *models.User
	mockUserRepo.EXPECT().Save(gomock.Any()).DoAndReturn(func(user *models.User) error {
		capturedUser = user // Capture the user argument
		return nil
	}).Times(1)

	mockValidator.EXPECT().Struct(gomock.Any()).Return(nil).Times(1)
	mockLogger.EXPECT().Info("User created", gomock.Any()).Times(1)

	err := userApp.Create(registerReq)

	assert.NoError(t, err)
	assert.NotNil(t, capturedUser)
	assert.Equal(t, registerReq.Email, capturedUser.Email)
	// Verify the password is a bcrypt hash
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(capturedUser.Password), []byte(registerReq.Password)))
	assert.WithinDuration(t, time.Now(), capturedUser.CreatedAt, time.Second) // Check if CreatedAt is recent
}

func TestUserApp_Create_PasswordMismatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	registerReq := &models.RegisterRequest{
		Email:                "test@example.com",
		Password:             "Password123!",
		PasswordConfirmation: "WrongPassword123!",
	}

	err := userApp.Create(registerReq)

	assert.Error(t, err)
	assert.Equal(t, customErr.ErrPasswordConfirmation, err)
}

func TestUserApp_Create_HashingError(t *testing.T) {
	// This test is tricky because bcrypt.GenerateFromPassword rarely fails with default cost
	// unless system resources are extremely constrained or password is too long (which bcrypt handles).
	// We're mostly testing that if it *did* fail, we'd return ErrPasswordHashing.
	// For this example, we'll assume a very long password might cause an issue,
	// or rely on the fact that the error is correctly returned if bcrypt.GenerateFromPassword itself errors.
	// A more direct way to test this path would be to wrap bcrypt.GenerateFromPassword in an interface
	// and mock it, but that might be overkill for this specific case.

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	// bcrypt has a maximum password length of 72 bytes.
	// Sending a password longer than that will result in an error from bcrypt.
	longPassword := string(make([]byte, 100))

	registerReq := &models.RegisterRequest{
		Email:                "test@example.com",
		Password:             longPassword,
		PasswordConfirmation: longPassword,
	}
	
	mockLogger.EXPECT().Error("Error hashing password", gomock.Any()).Times(1)

	err := userApp.Create(registerReq)

	assert.Error(t, err)
	// Depending on bcrypt's exact error for oversized passwords, it might not be ErrPasswordHashing directly
	// but our code should map it to that or a generic error. The code returns customErr.ErrPasswordHashing.
	assert.Equal(t, customErr.ErrPasswordHashing, err)
}


func TestUserApp_Create_ValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	registerReq := &models.RegisterRequest{
		Email:                "test@example.com",
		Password:             "Password123!",
		PasswordConfirmation: "Password123!",
	}

	expectedError := errors.New("validation failed")
	// We expect validation to be called on the user model *after* password has been hashed.
	mockValidator.EXPECT().Struct(gomock.Any()).Return(expectedError).Times(1)
	mockLogger.EXPECT().Error("Error validating user model", expectedError).Times(1)


	err := userApp.Create(registerReq)

	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
}

func TestUserApp_Create_RepositorySaveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockValidator := mocks.NewMockValidatorApplication(ctrl)
	mockLogger := mocks.NewMockLoggerApplication(ctrl)
	mockConfigurator := mocks.NewMockConfigApplication(ctrl)

	userApp := application.NewUserApp(mockUserRepo, mockValidator, mockLogger, mockConfigurator)

	registerReq := &models.RegisterRequest{
		Email:                "test@example.com",
		Password:             "Password123!",
		PasswordConfirmation: "Password123!",
	}

	expectedError := errors.New("database save error")
	mockUserRepo.EXPECT().Save(gomock.Any()).Return(expectedError).Times(1)
	mockValidator.EXPECT().Struct(gomock.Any()).Return(nil).Times(1)
	mockLogger.EXPECT().Error("Error creating user", expectedError).Times(1)


	err := userApp.Create(registerReq)

	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
}
