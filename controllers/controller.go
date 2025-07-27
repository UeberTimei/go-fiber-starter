package controllers

import (
	"go-fiber/views"

	"github.com/gofiber/fiber/v2"
)

type Controller struct{}

func NewController() *Controller {
	return &Controller{}
}

func (c *Controller) HelloWorld(ctx *fiber.Ctx) error {
	return views.RenderHelloWorld(ctx)
}
