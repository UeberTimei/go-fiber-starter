package main

import (
	"go-fiber/db"
	"go-fiber/routes"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var database *gorm.DB

func main() {
	app := fiber.New()

	database = db.InitDB()

	routes.SetupRoutes(app, database)

	app.Listen(":3000")
}
