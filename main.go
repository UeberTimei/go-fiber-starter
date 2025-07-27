package main

import (
	"go-fiber/db"
	"go-fiber/routes"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func main() {
	app := fiber.New()

	var database *gorm.DB = db.InitDB()

	routes.SetupRoutes(app, database)

	app.Listen(":3000")
}
