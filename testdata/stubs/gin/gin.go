// Package gin is a minimal stand-in for github.com/gin-gonic/gin used by routeflow tests.
package gin

type HandlerFunc func(*Context)

// IRoutes is what route registration returns, so calls can chain: g.POST(...).POST(...).
type IRoutes interface {
	Use(...HandlerFunc) IRoutes
	Handle(string, string, ...HandlerFunc) IRoutes
	GET(string, ...HandlerFunc) IRoutes
	POST(string, ...HandlerFunc) IRoutes
	DELETE(string, ...HandlerFunc) IRoutes
	PATCH(string, ...HandlerFunc) IRoutes
	PUT(string, ...HandlerFunc) IRoutes
	OPTIONS(string, ...HandlerFunc) IRoutes
	HEAD(string, ...HandlerFunc) IRoutes
}

type RouterGroup struct{}

type Engine struct{ RouterGroup }

func New() *Engine     { return &Engine{} }
func Default() *Engine { return &Engine{} }

func (e *Engine) Run(addr ...string) error { return nil }

func (g *RouterGroup) Group(relativePath string, handlers ...HandlerFunc) *RouterGroup { return g }
func (g *RouterGroup) Use(middleware ...HandlerFunc) IRoutes                           { return g }
func (g *RouterGroup) Handle(method, relativePath string, handlers ...HandlerFunc) IRoutes {
	return g
}
func (g *RouterGroup) GET(relativePath string, handlers ...HandlerFunc) IRoutes     { return g }
func (g *RouterGroup) POST(relativePath string, handlers ...HandlerFunc) IRoutes    { return g }
func (g *RouterGroup) PUT(relativePath string, handlers ...HandlerFunc) IRoutes     { return g }
func (g *RouterGroup) DELETE(relativePath string, handlers ...HandlerFunc) IRoutes  { return g }
func (g *RouterGroup) PATCH(relativePath string, handlers ...HandlerFunc) IRoutes   { return g }
func (g *RouterGroup) HEAD(relativePath string, handlers ...HandlerFunc) IRoutes    { return g }
func (g *RouterGroup) OPTIONS(relativePath string, handlers ...HandlerFunc) IRoutes { return g }

type H map[string]any

type Context struct{}

func (c *Context) JSON(code int, obj any)                   {}
func (c *Context) IndentedJSON(code int, obj any)           {}
func (c *Context) String(code int, format string, a ...any) {}
func (c *Context) Status(code int)                          {}
func (c *Context) AbortWithStatus(code int)                 {}
func (c *Context) AbortWithStatusJSON(code int, obj any)    {}
func (c *Context) ShouldBindJSON(obj any) error             { return nil }
func (c *Context) BindJSON(obj any) error                   { return nil }
func (c *Context) Param(key string) string                  { return "" }
func (c *Context) Query(key string) string                  { return "" }
func (c *Context) GetHeader(key string) string              { return "" }
func (c *Context) Next()                                    {}
func (c *Context) Set(key string, v any)                    {}
