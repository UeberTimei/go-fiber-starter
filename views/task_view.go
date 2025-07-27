package views

import (
	"go-fiber/models"

	"github.com/gofiber/fiber/v2"
)

func RenderTasks(ctx *fiber.Ctx, tasks []models.Task) error {
	return ctx.JSON(tasks)
}

func RenderTask(ctx *fiber.Ctx, task models.Task) error {
	return ctx.JSON(task)
}
