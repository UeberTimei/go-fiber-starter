package views

import (
	"go-fiber/models"

	"github.com/gofiber/fiber/v2"
)

func RenderHelloWorld(ctx *fiber.Ctx) error {
	return ctx.JSON(models.Message{Message: "Hello, world"})
}
