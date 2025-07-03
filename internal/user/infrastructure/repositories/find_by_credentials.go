package repositories

import (
	"context"
	"github.com/solrac97gr/go-jwt-auth/internal/user/domain/models"
	customErr "github.com/solrac97gr/go-jwt-auth/pkg/custom-errors"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
	"go.mongodb.org/mongo-driver/mongo"
)

func (repo *UserMongoDB) FindByCredentials(credentials *models.AuthRequest) (*models.User, error) {
	foundUser := new(models.User)

	// Find user by email first
	result := repo.database.Collection("users").FindOne(context.Background(), bson.D{
		{Key: "email", Value: credentials.Email},
	})

	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			repo.logger.Warn("User not found by email", "email", credentials.Email)
			return nil, customErr.ErrInvalidCredentials // User not found
		}
		repo.logger.Error("Error finding user by email", result.Err())
		return nil, customErr.ErrInvalidCredentials // Return a generic error to avoid leaking info
	}

	err := result.Decode(foundUser)
	if err != nil {
		repo.logger.Error("Error decoding user", err)
		return nil, customErr.ErrInvalidCredentials // Return a generic error
	}

	// Now compare the provided password with the stored hash
	err = bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(credentials.Password))
	if err != nil {
		// Password doesn't match or other bcrypt error
		repo.logger.Warn("Password comparison failed for user", "email", credentials.Email, "error", err)
		return nil, customErr.ErrInvalidCredentials // Password mismatch
	}

	// Passwords match
	foundUser.Password = "" // Clear password before returning to prevent accidental exposure
	return foundUser, nil
}
