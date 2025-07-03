package application

import (
	"github.com/solrac97gr/go-jwt-auth/internal/user/domain/models"
	customErr "github.com/solrac97gr/go-jwt-auth/pkg/custom-errors"
	"golang.org/x/crypto/bcrypt"
	"time"
)

func (app *UserApp) Create(registerReq *models.RegisterRequest) error {
	if registerReq.Password != registerReq.PasswordConfirmation {
		return customErr.ErrPasswordConfirmation
	}

	// It's good practice to validate the RegisterRequest struct first,
	// especially for password complexity rules using utils.IsValid if that's its purpose.
	// For example:
	// if !utils.IsValid(registerReq.Password) {
	// 	 return customErr.ErrPasswordFormat
	// }

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(registerReq.Password), bcrypt.DefaultCost)
	if err != nil {
		app.logger.Error("Error hashing password", err)
		return customErr.ErrPasswordHashing // Ensure this error is defined or use a generic one
	}

	user := new(models.User)
	user.Email = registerReq.Email
	user.Password = string(hashedPassword) // Store the hashed password
	user.CreatedAt = time.Now()

	// The user struct validation should now be against the hashed password if any validation rules apply to the hash itself.
	// However, most password validation (like complexity) should happen on registerReq.Password *before* hashing.
	if err := app.validator.Struct(user); err != nil {
		app.logger.Error("Error validating user model", err)
		return err
	}

	err = app.repo.Save(user)
	if err != nil {
		app.logger.Error("Error creating user", err)
		return err
	}

	app.logger.Info("User created", user)
	return nil
}
