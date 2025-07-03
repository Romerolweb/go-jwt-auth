package models

import (
	customErr "github.com/solrac97gr/go-jwt-auth/pkg/custom-errors"
	"github.com/solrac97gr/go-jwt-auth/pkg/utils" // Will be used by RegisterRequest, might be removed from here if not used otherwise
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/mail"
	"time"
)

type User struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Email     string             `json:"email" bson:"email"`
	Password  string             `json:"password" bson:"password"` // This will store the bcrypt hash
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
}

func (u *User) Validate() error {
	if u.Email == "" {
		return customErr.ErrEmailRequired
	}
	// Password validation during creation will be for the plain text password.
	// This model's password field will hold the hash.
	// The RegisterRequest model should validate the plain text password.
	if u.Password == "" { // This check is for the hashed password; ensures it's not empty before saving.
		return customErr.ErrPasswordRequired
	}
	// The utils.IsValid check was for specific password complexity rules on the plaintext password.
	// This should be done on the input DTO (RegisterRequest) that holds the plaintext password.
	// if !utils.IsValid(u.Password) { // Assuming u.Password is now the hash
	// 	return customErr.ErrPasswordFormat
	// }
	if u.CreatedAt.IsZero() {
		return customErr.ErrCreateAtRequired
	}
	_, err := mail.ParseAddress(u.Email)
	if err != nil {
		return customErr.ErrInvalidEmail
	}
	return nil
}
