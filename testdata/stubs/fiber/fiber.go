// Package fiber is a minimal stand-in for github.com/gofiber/fiber/v2 used by routeflow tests.
package fiber

const (
	StatusOK         = 200
	StatusCreated    = 201
	StatusBadRequest = 400
	StatusNotFound   = 404
)

type Handler = func(*Ctx) error

type Map map[string]any

type Router interface {
	Use(args ...any) Router
	Get(path string, handlers ...Handler) Router
	Post(path string, handlers ...Handler) Router
	Put(path string, handlers ...Handler) Router
	Delete(path string, handlers ...Handler) Router
	Patch(path string, handlers ...Handler) Router
	Head(path string, handlers ...Handler) Router
	Options(path string, handlers ...Handler) Router
	All(path string, handlers ...Handler) Router
	Group(prefix string, handlers ...Handler) Router
}

type App struct{}

func New() *App { return &App{} }

func (app *App) Listen(addr string) error                        { return nil }
func (app *App) Use(args ...any) Router                          { return app }
func (app *App) Get(path string, handlers ...Handler) Router     { return app }
func (app *App) Post(path string, handlers ...Handler) Router    { return app }
func (app *App) Put(path string, handlers ...Handler) Router     { return app }
func (app *App) Delete(path string, handlers ...Handler) Router  { return app }
func (app *App) Patch(path string, handlers ...Handler) Router   { return app }
func (app *App) Head(path string, handlers ...Handler) Router    { return app }
func (app *App) Options(path string, handlers ...Handler) Router { return app }
func (app *App) All(path string, handlers ...Handler) Router     { return app }
func (app *App) Group(prefix string, handlers ...Handler) Router { return &Group{} }

type Group struct{}

func (g *Group) Use(args ...any) Router                          { return g }
func (g *Group) Get(path string, handlers ...Handler) Router     { return g }
func (g *Group) Post(path string, handlers ...Handler) Router    { return g }
func (g *Group) Put(path string, handlers ...Handler) Router     { return g }
func (g *Group) Delete(path string, handlers ...Handler) Router  { return g }
func (g *Group) Patch(path string, handlers ...Handler) Router   { return g }
func (g *Group) Head(path string, handlers ...Handler) Router    { return g }
func (g *Group) Options(path string, handlers ...Handler) Router { return g }
func (g *Group) All(path string, handlers ...Handler) Router     { return g }
func (g *Group) Group(prefix string, handlers ...Handler) Router { return g }

type Ctx struct{}

func (c *Ctx) Next() error                                      { return nil }
func (c *Ctx) BodyParser(out any) error                         { return nil }
func (c *Ctx) Params(key string, defaultValue ...string) string { return "" }
func (c *Ctx) Query(key string, defaultValue ...string) string  { return "" }
func (c *Ctx) Status(status int) *Ctx                           { return c }
func (c *Ctx) JSON(data any) error                              { return nil }
func (c *Ctx) SendStatus(status int) error                      { return nil }
func (c *Ctx) SendString(body string) error                     { return nil }
