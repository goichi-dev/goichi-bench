package apps

import (
	"time"

	"github.com/goichi-dev/goichi"
	"github.com/goichi-dev/goichi/core"
	"github.com/valyala/fasthttp"
)

// The goichi variants take goichi's defaults away one at a time, to show where
// its cost per request goes. They serve the same routes as "goichi" through
// goichi's own router; only the server settings and the default middleware
// differ. They are measured only when named with -frameworks.
func init() {
	registerVariant("gx-notimeout", func() *App { return goichiVariant("gx-notimeout", true, false, false) })
	registerVariant("gx-nomw", func() *App { return goichiVariant("gx-nomw", false, true, false) })
	registerVariant("gx-bare", func() *App { return goichiVariant("gx-bare", false, false, true) })
}

type goichiRoutes interface {
	GET(path string, h goichi.Handler, m ...goichi.Middleware) *goichi.Route
	POST(path string, h goichi.Handler, m ...goichi.Middleware) *goichi.Route
}

func addGoichiRoutes(r goichiRoutes) {
	r.GET("/ping", func(c *core.Context) error {
		c.RequestCtx.SetContentType("text/plain; charset=utf-8")
		c.RequestCtx.SetBodyString("pong")
		return nil
	})
	r.GET("/user/:id", func(c *core.Context) error {
		return c.JSON(IDResult{ID: c.Param("id")})
	})
	r.GET("/user/:id/posts/:pid/comments/:cid", func(c *core.Context) error {
		return c.JSON(ParamsResult{User: c.Param("id"), Post: c.Param("pid"), Comment: c.Param("cid")})
	})
	r.GET("/json", func(c *core.Context) error { return c.JSON(SampleUser) })
	r.POST("/echo", func(c *core.Context) error {
		var req EchoRequest
		if err := c.Bind(&req); err != nil {
			return err
		}
		return c.JSON(req)
	})
	for _, p := range fillerPaths(colonParam) {
		r.GET(p, func(c *core.Context) error { return c.JSON(IDResult{ID: c.Param("id")}) })
	}
}

// goichiVariant builds goichi's router and serves it on a fasthttp.Server set
// up the way goichi's Listen does, minus what the flags turn off:
// stockMiddleware keeps goichi.New's Recover and SecurityHeaders, timeouts
// keeps its 60s read, 60s write and 120s idle timeouts, and bare also drops
// fasthttp's Server response header.
func goichiVariant(name string, stockMiddleware, timeouts, bare bool) *App {
	var handler fasthttp.RequestHandler
	if stockMiddleware {
		show := false
		app := goichi.New(goichi.Config{Server: goichi.ServerConfig{AppName: "bench", ShowStartup: &show}})
		addGoichiRoutes(app)
		handler = app.Router.HandleRequest
	} else {
		r := goichi.NewRouter(false, false)
		addGoichiRoutes(r)
		handler = r.HandleRequest
	}
	guarded := func(ctx *fasthttp.RequestCtx) {
		defer func() { _ = recover() }()
		handler(ctx)
	}
	srv := &fasthttp.Server{Handler: guarded, MaxRequestBodySize: 30 << 20}
	if timeouts {
		srv.ReadTimeout, srv.WriteTimeout, srv.IdleTimeout = 60*time.Second, 60*time.Second, 120*time.Second
	}
	if bare {
		srv.NoDefaultServerHeader = true
	}
	return &App{
		Name:     name,
		Kind:     KindFastHTTP,
		Stack:    "fasthttp",
		FastHTTP: handler,
		Listen:   srv.ListenAndServe,
	}
}
