// Package fiberapi registers a few routes on a fiber app.
package fiberapi

import "github.com/gofiber/fiber/v2"

type item struct{ Name string }

func Logger(c *fiber.Ctx) error { return c.Next() }
func Admin(c *fiber.Ctx) error  { return c.Next() }
func Audit(c *fiber.Ctx) error  { return c.Next() }

// Register builds a fiber app with three routes.
func Register() *fiber.App {
	app := fiber.New()
	app.Use(Logger)
	app.Get("/fiber/items/:id", getItem)
	api := app.Group("/fiber/admin", Admin)
	api.Post("/items", Audit, createItem)
	app.All("/fiber/ping", ping)
	return app
}

func getItem(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(item{Name: id})
}

func createItem(c *fiber.Ctx) error {
	var in item
	if err := c.BodyParser(&in); err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	return c.Status(fiber.StatusCreated).JSON(in)
}

func ping(c *fiber.Ctx) error { return c.SendString("pong") }
