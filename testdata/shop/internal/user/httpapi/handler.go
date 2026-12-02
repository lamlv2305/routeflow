package httpapi

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"

	"shop/internal/user"
)

type Handler struct{ svc user.Service }

func New(svc user.Service) *Handler { return &Handler{svc: svc} }

var dynPath = "/dyn"

func (h *Handler) Register(g *gin.RouterGroup) {
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.POST("", Audit(), h.Create)
	g.GET(dynPath, h.Get)
}

func Audit() gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }

type userDTO struct{ ID, Name string }

func toDTO(u user.User) userDTO { return userDTO{ID: u.ID, Name: u.Name} }

func (h *Handler) Get(c *gin.Context) {
	u, err := h.svc.Get(context.Background(), c.Param("id"))
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, toDTO(u))
}

func (h *Handler) Update(c *gin.Context) {
	var u user.User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	u.ID = c.Param("id")
	switch err := h.svc.Update(context.Background(), u); {
	case errors.Is(err, user.ErrNotFound):
		c.JSON(404, gin.H{"error": "not found"})
	case errors.Is(err, user.ErrConflict):
		c.JSON(409, gin.H{"error": "conflict"})
	case errors.Is(err, user.ErrInvalid):
		c.JSON(422, gin.H{"error": "invalid"})
	case err != nil:
		c.JSON(500, gin.H{"error": err.Error()})
	default:
		c.JSON(200, toDTO(u))
	}
}

func (h *Handler) Create(c *gin.Context) {
	var u user.User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, u)
}
