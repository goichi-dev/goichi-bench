package apps

import (
	"strconv"
	"sync/atomic"
	"time"

	"github.com/goichi-dev/goichi"
	"github.com/goichi-dev/goichi/core"
	"github.com/goichi-dev/goichi/middleware"
	"github.com/goichi-dev/goichi/session"
	"github.com/valyala/fasthttp"
)

// These serve the routes of "goichi" behind one middleware that keeps answers or
// runs the handler on a copy of the request, to compare goichi versions. The load
// generator sends the same requests to every framework, so what the middleware
// reads is put on the request by a middleware in front, which costs the same in
// every version. They are measured only when named with -frameworks.
func init() {
	registerVariant("gx-cache", func() *App {
		return goichiBehind("gx-cache", middleware.Cache(middleware.CacheConfig{TTL: time.Hour}))
	})
	registerVariant("gx-timeout", func() *App {
		return goichiBehind("gx-timeout", middleware.Timeout(time.Minute))
	})
	registerVariant("gx-idempotency", func() *App {
		var n atomic.Uint64
		return goichiBehind("gx-idempotency", withHeader(func(h *fasthttp.RequestHeader) {
			h.Set("Idempotency-Key", strconv.FormatUint(n.Add(1), 10))
		}), middleware.Idempotency(middleware.IdempotencyConfig{}))
	})
	registerVariant("gx-session", buildGoichiSession)
}

func withHeader(set func(h *fasthttp.RequestHeader)) goichi.Middleware {
	return func(next goichi.Handler) goichi.Handler {
		return func(c *core.Context) error {
			set(&c.RequestCtx.Request.Header)
			return next(c)
		}
	}
}

func goichiBehind(name string, m ...goichi.Middleware) *App {
	show := false
	app := goichi.New(goichi.Config{Server: goichi.ServerConfig{AppName: "bench", ShowStartup: &show}})
	app.Use(m...)
	addGoichiRoutes(app)
	return &App{
		Name:     name,
		Kind:     KindFastHTTP,
		Stack:    "fasthttp",
		FastHTTP: app.Router.HandleRequest,
		Listen:   app.Listen,
	}
}

// buildGoichiSession answers a signed-in visitor: every request loads a session and
// reads a value of it.
func buildGoichiSession() *App {
	sessions := session.New(session.Config{Store: session.NewMemoryStore()})
	login := goichi.New()
	login.GET("/", func(c *core.Context) error { return session.Get(c).Set("user", 7) }, sessions)
	ctx := new(fasthttp.RequestCtx)
	ctx.Init(new(fasthttp.Request), nil, nil)
	login.Router.HandleRequest(ctx)
	var cookie fasthttp.Cookie
	cookie.SetKey("session")
	if !ctx.Response.Header.Cookie(&cookie) {
		panic("gx-session: no session cookie")
	}
	id := string(cookie.Value())

	return goichiBehind("gx-session", withHeader(func(h *fasthttp.RequestHeader) { h.SetCookie("session", id) }), sessions,
		func(next goichi.Handler) goichi.Handler {
			return func(c *core.Context) error {
				var user int
				if ok, err := session.Get(c).Get("user", &user); err != nil || !ok {
					return c.Unauthorized("no session")
				}
				return next(c)
			}
		})
}
