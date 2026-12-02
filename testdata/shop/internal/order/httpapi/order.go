package httpapi

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"shop/internal/order"
	"shop/internal/platform"
)

func Register(g *gin.RouterGroup, svc order.Service, mux *http.ServeMux) {
	g.POST("/orders", placeOrder(svc))
	g.GET("/orders/latest", func(c *gin.Context) { c.Status(204) })
	g.DELETE("/orders/:id", CancelOrder)
	mux.Handle("GET /orders/export", http.HandlerFunc(export))
	mux.Handle("GET /orders/traced", otelhttp.NewHandler(http.HandlerFunc(export), "export"))
	handlers := map[string]gin.HandlerFunc{"x": CancelOrder}
	g.PUT("/orders/:id", handlers["x"])
}

func placeOrder(svc order.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var o order.Order
		if err := c.ShouldBindJSON(&o); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		out, err := svc.Place(context.Background(), o)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, out)
	}
}

func CancelOrder(c *gin.Context) { c.Status(204) }

func export(w http.ResponseWriter, r *http.Request) {
	platform.WriteJSON(w, http.StatusCreated, map[string]string{"ok": "1"})
}
