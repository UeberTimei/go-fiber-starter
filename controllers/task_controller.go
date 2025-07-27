package controllers

import (
	"fmt"
	"go-fiber/models"
	"go-fiber/views"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type TaskController struct {
	db        *gorm.DB
	validator *validator.Validate
}

func NewTaskController(db *gorm.DB) *TaskController {
	return &TaskController{db: db, validator: validator.New()}
}

func (c *TaskController) GetAllTasks(ctx *fiber.Ctx) error {
	var tasks []models.Task
	if err := c.db.Find(&tasks).Error; err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Cannot fetch tasks"})
	}
	return views.RenderTasks(ctx, tasks)
}

func (c *TaskController) GetTask(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid task ID"})
	}
	var task models.Task
	if err := c.db.First(&task, id).Error; err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Task not found"})
	}
	return views.RenderTask(ctx, task)
}

func (c *TaskController) CreateTask(ctx *fiber.Ctx) error {
	task := new(models.Task)
	if err := ctx.BodyParser(task); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := c.validator.Struct(task); err != nil {
		var errors []string
		for _, err := range err.(validator.ValidationErrors) {
			errors = append(errors, fmt.Sprintf("Field %s: %s", err.Field(), err.Tag()))
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": strings.Join(errors, ", ")})
	}

	if err := c.db.Create(task).Error; err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Cannot create task"})
	}
	return views.RenderTask(ctx, *task)
}

func (c *TaskController) UpdateTask(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid task ID"})
	}

	var task models.Task
	if err := c.db.First(&task, id).Error; err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Task not found"})
	}

	updates := make(map[string]interface{})
	if err := ctx.BodyParser(&updates); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := c.db.Model(&task).Updates(updates).Error; err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Cannot update task"})
	}

	return views.RenderTask(ctx, task)
}

func (c *TaskController) DeleteTask(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid task ID"})
	}
	var task models.Task
	if err := c.db.First(&task, id).Error; err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Task not found"})
	}
	if err := c.db.Delete(&task).Error; err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Cannot delete task"})
	}
	return ctx.Status(fiber.StatusNoContent).Send(nil)
}
