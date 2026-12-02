package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	"shop/gen/userv1"
	"shop/gen/userv1/userv1connect"
	"shop/internal/health"
	orderapi "shop/internal/order/httpapi"
	"shop/internal/user"
	"shop/internal/user/connectapi"
	"shop/internal/user/grpcapi"
	"shop/internal/user/httpapi"
)

type App struct {
	api *gin.RouterGroup
}

func RequestID() gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }
func Auth() gin.HandlerFunc      { return func(c *gin.Context) { c.Next() } }

func Deposit(c *gin.Context)    { c.Status(204) }
func Withdrawal(c *gin.Context) { c.Status(204) }

func main() {
	r := gin.New()
	r.Use(RequestID())
	api := r.Group("/api/v1", Auth())
	app := &App{api: api}

	h := httpapi.New(user.NewService(nil, nil, nil))
	h.Register(app.api.Group("/users"))
	h.Register(r.Group("/admin/users"))
	r.Group("/hooks").
		Use(Auth()).
		POST("/deposit", Deposit).
		POST("/withdrawal", Withdrawal)

	mux := http.NewServeMux()
	health.Register(mux)
	orderapi.Register(api, nil, mux)

	gs := grpc.NewServer()
	userv1.RegisterUserServiceServer(gs, grpcapi.New(user.NewService(nil, nil, nil)))
	mux.Handle(userv1connect.NewUserServiceHandler(connectapi.New(user.NewService(nil, nil, nil))))

	_ = http.ListenAndServe(":8080", mux)
	_ = r.Run()
}
