package gin

import (
	"encoding/json"
	"net/http"
	"strings"
)

const ReleaseMode = "release"

type H map[string]any
type HandlerFunc func(*Context)
type Engine struct {
	mux *http.ServeMux
	mw  []HandlerFunc
	no  HandlerFunc
}
type RouterGroup struct {
	base string
	e    *Engine
}
type Context struct {
	Writer  http.ResponseWriter
	Request *http.Request
	params  map[string]string
	aborted bool
}

func SetMode(string)                                               {}
func New() *Engine                                                 { return &Engine{mux: http.NewServeMux()} }
func Recovery() HandlerFunc                                        { return func(c *Context) {} }
func (e *Engine) Use(h ...HandlerFunc)                             { e.mw = append(e.mw, h...) }
func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) { e.mux.ServeHTTP(w, r) }
func (e *Engine) GET(p string, h HandlerFunc)                      { e.handle("GET", p, h) }
func (e *Engine) POST(p string, h HandlerFunc)                     { e.handle("POST", p, h) }
func (e *Engine) Group(b string) *RouterGroup                      { return &RouterGroup{base: b, e: e} }
func (g *RouterGroup) GET(p string, h HandlerFunc)                 { g.e.GET(g.base+p, h) }
func (g *RouterGroup) POST(p string, h HandlerFunc)                { g.e.POST(g.base+p, h) }
func (e *Engine) StaticFS(prefix string, fs http.FileSystem) {
	e.mux.Handle(prefix+"/", http.StripPrefix(prefix+"/", http.FileServer(fs)))
}
func (e *Engine) NoRoute(h HandlerFunc) { e.no = h }
func (e *Engine) handle(method, pat string, h HandlerFunc) {
	e.mux.HandleFunc(toPattern(pat), func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.WriteHeader(405)
			return
		}
		c := &Context{Writer: w, Request: r, params: extract(pat, r.URL.Path)}
		for _, m := range e.mw {
			m(c)
			if c.aborted {
				return
			}
		}
		h(c)
	})
}
func toPattern(p string) string {
	parts := strings.Split(p, "/")
	for i, x := range parts {
		if strings.HasPrefix(x, ":") {
			parts[i] = ""
			return strings.Join(parts[:i], "/") + "/"
		}
	}
	return p
}
func extract(pat, path string) map[string]string {
	m := map[string]string{}
	a := strings.Split(strings.Trim(pat, "/"), "/")
	b := strings.Split(strings.Trim(path, "/"), "/")
	for i, x := range a {
		if i < len(b) && strings.HasPrefix(x, ":") {
			m[strings.TrimPrefix(x, ":")] = b[i]
		}
	}
	return m
}
func (c *Context) JSON(code int, v any) {
	c.Writer.Header().Set("Content-Type", "application/json")
	c.Writer.WriteHeader(code)
	_ = json.NewEncoder(c.Writer).Encode(v)
}
func (c *Context) String(code int, s string) {
	c.Writer.WriteHeader(code)
	_, _ = c.Writer.Write([]byte(s))
}
func (c *Context) Data(code int, ct string, b []byte) {
	c.Writer.Header().Set("Content-Type", ct)
	c.Writer.WriteHeader(code)
	_, _ = c.Writer.Write(b)
}
func (c *Context) Header(k, v string)       { c.Writer.Header().Set(k, v) }
func (c *Context) AbortWithStatus(code int) { c.aborted = true; c.Writer.WriteHeader(code) }
func (c *Context) Next()                    {}
func (c *Context) Param(k string) string    { return c.params[k] }
func (c *Context) Query(k string) string    { return c.Request.URL.Query().Get(k) }
func (c *Context) DefaultQuery(k, d string) string {
	if v := c.Query(k); v != "" {
		return v
	}
	return d
}
func (c *Context) GetHeader(k string) string { return c.Request.Header.Get(k) }
