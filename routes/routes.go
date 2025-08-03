package routes

import (
	"go-fiber/controllers"
	"go-fiber/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	helloController := controllers.NewController()
	taskController := controllers.NewTaskController(db)
	authController := controllers.NewAuthController(db)

	api := app.Group("/api/v1")
	api.Use(logger.New())

	// Authentication routes
	api.Post("/register", authController.Register)
	api.Post("/login", authController.Login)

	// Task management routes
	tasks := api.Group("/tasks")
	tasks.Get("/", taskController.GetAllTasks).Get("/:id", taskController.GetTask)
	tasksProtected := tasks.Group("/", middleware.JWTProtected())
	tasksProtected.Post("/", taskController.CreateTask).Put("/:id", taskController.UpdateTask).Delete("/:id", taskController.DeleteTask)

	app.Get("/", helloController.HelloWorld)
}
