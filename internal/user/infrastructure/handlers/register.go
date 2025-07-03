package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/solrac97gr/go-jwt-auth/internal/user/domain/models"
)

// Register godoc
// @Summary Register a new user
// @Description Register a new user
// @Accept json
// @Produce json
// @Tags User
// @Param Body body models.RegisterRequest true "Register"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /register [post]
func (hdl *UserHdl) Register(ctx *fiber.Ctx) error {
	authReq := new(models.RegisterRequest)
	if err := ctx.BodyParser(authReq); err != nil {
		hdl.logger.Error(err.Error())
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	err := hdl.app.Create(authReq)
	if err != nil {
		hdl.logger.Error("Error creating user in handler", "error", err.Error())
		// Specific, client-safe errors can be checked here
		// For example, if customErr.ErrUserAlreadyExists was a thing:
		// if errors.Is(err, customErr.ErrUserAlreadyExists) {
		// 	return ctx.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		// }
		// For ErrPasswordConfirmation, which is a client fault:
		if err == customErr.ErrPasswordConfirmation {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		// For ErrPasswordHashing, it's a server-side issue during user creation
		if err == customErr.ErrPasswordHashing {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to process registration due to an internal error."})
		}
		// For other validation errors that might come from app.validator.Struct(user) if not caught earlier
		// or other specific custom errors returned by app.Create that are client-actionable:
		// It's generally better to map specific known errors to specific HTTP statuses and messages.
		// For truly unexpected errors:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "An unexpected error occurred during registration.",
		})
	}
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User created successfully",
	})
}
