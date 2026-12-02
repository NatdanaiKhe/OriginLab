package httpx

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func ParseUUIDParam(c fiber.Ctx) (uuid.UUID, error) {
	id := c.Params("id")
	if id == "" {
		return uuid.Nil, fiber.ErrBadRequest
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, fiber.ErrBadRequest
	}
	return parsedID, nil
}
