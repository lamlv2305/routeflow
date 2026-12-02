// Package echoapi registers a few routes on an echo router.
package echoapi

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type item struct{ Name string }

func Logger(next echo.HandlerFunc) echo.HandlerFunc { return next }
func Admin(next echo.HandlerFunc) echo.HandlerFunc  { return next }
func Audit(next echo.HandlerFunc) echo.HandlerFunc  { return next }

// Register builds an echo router with three routes.
func Register() *echo.Echo {
	e := echo.New()
	e.Use(Logger)
	e.GET("/echo/items/:id", getItem)
	g := e.Group("/echo/admin", Admin)
	g.POST("/items", createItem, Audit)
	e.Add("DELETE", "/echo/items/:id", deleteItem)
	return e
}

func getItem(c echo.Context) error {
	return c.JSON(http.StatusOK, item{Name: c.Param("id")})
}

func createItem(c echo.Context) error {
	var in item
	if err := c.Bind(&in); err != nil {
		return c.String(http.StatusBadRequest, "bad input")
	}
	return c.JSON(http.StatusCreated, in)
}

func deleteItem(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
