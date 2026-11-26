package router

import (
	"fmt"
	"sync"

	"github.com/gin-gonic/gin"
)

type APIInfo struct {
	Path        string
	Method      string
	Name        string
	Desc        string
	RequireAuth bool
}

type Engine struct {
	*gin.Engine
	apisMux       sync.Mutex
	apis          []APIInfo
	nameMap       map[string]APIInfo
	pathMethodMap map[string]APIInfo
}

func New(opts ...gin.OptionFunc) *Engine {
	return newEngine(gin.New(opts...))
}

func Default(opts ...gin.OptionFunc) *Engine {
	return newEngine(gin.Default(opts...))
}

func newEngine(engine *gin.Engine) *Engine {
	return &Engine{
		Engine:        engine,
		apis:          make([]APIInfo, 0),
		nameMap:       make(map[string]APIInfo),
		pathMethodMap: make(map[string]APIInfo),
	}
}

func (e *Engine) Group(path string, handlers ...gin.HandlerFunc) *RouterGroup {
	return &RouterGroup{
		RouterGroup: e.Engine.Group(path, handlers...),
		engine:      e,
		basePath:    path,
	}
}

func (e *Engine) GET(path, name, desc string, handlers ...gin.HandlerFunc) gin.IRoutes {
	e.collectAPI("GET", path, name, desc, false)
	return e.Engine.GET(path, handlers...)
}

func (e *Engine) POST(path, name, desc string, handlers ...gin.HandlerFunc) gin.IRoutes {
	e.collectAPI("POST", path, name, desc, false)
	return e.Engine.POST(path, handlers...)
}

func (e *Engine) PUT(path, name, desc string, handlers ...gin.HandlerFunc) gin.IRoutes {
	e.collectAPI("PUT", path, name, desc, false)
	return e.Engine.PUT(path, handlers...)
}

func (e *Engine) DELETE(path, name, desc string, handlers ...gin.HandlerFunc) gin.IRoutes {
	e.collectAPI("DELETE", path, name, desc, false)
	return e.Engine.DELETE(path, handlers...)
}

type RouterGroup struct {
	*gin.RouterGroup
	engine      *Engine
	basePath    string
	requireAuth bool
}

func (g *RouterGroup) Group(path string, handlers ...gin.HandlerFunc) *RouterGroup {
	return &RouterGroup{
		RouterGroup: g.RouterGroup.Group(path, handlers...),
		engine:      g.engine,
		basePath:    g.basePath + path,
		requireAuth: g.requireAuth,
	}
}

func (g *RouterGroup) Use(handlers ...gin.HandlerFunc) *RouterGroup {
	g.RouterGroup.Use(handlers...)
	return g
}

func (g *RouterGroup) RequireAuth() *RouterGroup {
	g.requireAuth = true
	return g
}

func (g *RouterGroup) GET(path, name, desc string, handlers ...gin.HandlerFunc) gin.IRoutes {
	g.engine.collectAPI("GET", g.basePath+path, name, desc, g.requireAuth)
	return g.RouterGroup.GET(path, handlers...)
}

func (g *RouterGroup) POST(path, name, desc string, handlers ...gin.HandlerFunc) gin.IRoutes {
	g.engine.collectAPI("POST", g.basePath+path, name, desc, g.requireAuth)
	return g.RouterGroup.POST(path, handlers...)
}

func (g *RouterGroup) PUT(path, name, desc string, handlers ...gin.HandlerFunc) gin.IRoutes {
	g.engine.collectAPI("PUT", g.basePath+path, name, desc, g.requireAuth)
	return g.RouterGroup.PUT(path, handlers...)
}

func (g *RouterGroup) DELETE(path, name, desc string, handlers ...gin.HandlerFunc) gin.IRoutes {
	g.engine.collectAPI("DELETE", g.basePath+path, name, desc, g.requireAuth)
	return g.RouterGroup.DELETE(path, handlers...)
}

func (e *Engine) collectAPI(method, path, name, desc string, requireAuth bool) {
	e.apisMux.Lock()
	defer e.apisMux.Unlock()

	if existing, exists := e.nameMap[name]; exists {
		panic(fmt.Sprintf("路由名称重复: %q 已用于 %s %s", name, existing.Method, existing.Path))
	}
	key := method + ":" + path
	if existing, exists := e.pathMethodMap[key]; exists {
		panic(fmt.Sprintf("路由冲突: %s %s 已定义为 %q", method, path, existing.Name))
	}

	info := APIInfo{Method: method, Path: path, Name: name, Desc: desc, RequireAuth: requireAuth}
	e.apis = append(e.apis, info)
	e.nameMap[name] = info
	e.pathMethodMap[key] = info
}

func (e *Engine) GetAPIs() []APIInfo {
	e.apisMux.Lock()
	defer e.apisMux.Unlock()
	result := make([]APIInfo, len(e.apis))
	copy(result, e.apis)
	return result
}
