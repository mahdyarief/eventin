package middlewares

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/storefront"
)

// ErrorHandler renders handler errors: validation failures as 422 with the
// field list, apperr kinds with their status, and anything unknown as a
// generic 500 that is logged but never leaked.
func ErrorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var sve *storefront.ValidationError
		if errors.As(err, &sve) {
			issues := sve.Issues
			if issues == nil {
				issues = []storefront.Issue{}
			}
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"message": sve.Message,
				"errors":  issues,
			})
		}

		var ve *lib.ErrValidationFailed
		if errors.As(err, &ve) {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(lib.WrapValidationError(ve.MessageRecord))
		}

		var fe *fiber.Error
		if errors.As(err, &fe) {
			return c.Status(fe.Code).JSON(fiber.Map{"message": fe.Message})
		}

		status, message := apperr.From(err)
		if status >= fiber.StatusInternalServerError {
			logger.Error("request failed",
				"request_id", lib.RequestID(c),
				"method", c.Method(),
				"path", RedactPII(c.Path()),
				"error", RedactError(err),
			)
		}
		return c.Status(status).JSON(fiber.Map{"message": message})
	}
}
