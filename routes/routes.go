package routes

import (
	"go-fiber/controllers"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	helloController := controllers.NewController()
	taskController := controllers.NewTaskController(db)

	api := app.Group("/api/v1")

	tasks := api.Group("/tasks")
	tasks.Get("/", taskController.GetAllTasks)
	tasks.Get("/:id", taskController.GetTask)
	tasks.Post("/", taskController.CreateTask)
	tasks.Put("/:id", taskController.UpdateTask)
	tasks.Delete("/:id", taskController.DeleteTask)

	app.Get("/", helloController.HelloWorld)
}
