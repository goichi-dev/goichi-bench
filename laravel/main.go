// Command bench-laravel serves the benchmark's REST routes with Laravel for Go.
// It lives in its own module because Laravel for Go needs a newer Go than the
// rest of goichi-bench, and is driven by cmd/goichi-bench like the Rust
// frameworks: started with -framework, -addr and -threads, measured over HTTP
// only.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

const fillerRoutes = 150

type idResult struct {
	ID string `json:"id"`
}

type paramsResult struct {
	User    string `json:"user"`
	Post    string `json:"post"`
	Comment string `json:"comment"`
}

type user struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Email   string   `json:"email"`
	Active  bool     `json:"active"`
	Balance float64  `json:"balance"`
	Tags    []string `json:"tags"`
}

type echoRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

var sampleUser = user{
	ID:      1,
	Name:    "Somchai Jaidee",
	Email:   "somchai@example.com",
	Active:  true,
	Balance: 1234.56,
	Tags:    []string{"staff", "verified", "th"},
}

func main() {
	framework := flag.String("framework", "laravel", "laravel | laravel-bare")
	addr := flag.String("addr", "127.0.0.1:18080", "listen address")
	threads := flag.Int("threads", runtime.NumCPU(), "GOMAXPROCS for the server")
	flag.Parse()

	runtime.GOMAXPROCS(*threads)

	app, err := newApp(*framework, *addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer func() { _ = app.Close() }()

	if err := app.Serve(context.Background(), *addr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// newApp builds the application. laravel registers the routes as API routes
// at the root, behind Laravel's default global and API middleware;
// laravel-bare registers them as bare routes with every middleware stack
// emptied. APP_URL names the address served, as a deployed application's
// does, so TrustHosts accepts the requests and still checks each one.
func newApp(framework, addr string) (*laravel.App, error) {
	cfg := config.FromEnv(config.NewEnv(map[string]string{
		"APP_ENV":   "production",
		"APP_DEBUG": "false",
		"APP_URL":   "http://" + addr,
	}))
	opts := laravel.Options{
		Config: cfg,
		Logger: slog.New(slog.DiscardHandler),
	}
	switch framework {
	case "laravel":
		opts.Routes = laravel.Routes{
			APIPrefix: "/",
			API:       func(route *routing.Router, _ *config.Config) { routes(route) },
		}
	case "laravel-bare":
		opts.Routes = laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) { routes(route) },
		}
		opts.Middleware = func(m *laravel.Middleware, _ *config.Config) {
			m.Global, m.Web, m.API = nil, nil, nil
		}
	default:
		return nil, fmt.Errorf("unknown framework %q (have laravel, laravel-bare)", framework)
	}
	return laravel.New(opts)
}

func routes(route *routing.Router) {
	route.Get("/ping", func(*web.Request) *web.Response {
		return web.Text("pong")
	})

	route.Get("/user/{id}", func(r *web.Request) *web.Response {
		return web.JSON(idResult{ID: r.PathValue("id")})
	})

	route.Get("/user/{id}/posts/{pid}/comments/{cid}", func(r *web.Request) *web.Response {
		return web.JSON(paramsResult{
			User:    r.PathValue("id"),
			Post:    r.PathValue("pid"),
			Comment: r.PathValue("cid"),
		})
	})

	route.Get("/json", func(*web.Request) *web.Response {
		return web.JSON(sampleUser)
	})

	route.Post("/echo", func(r *web.Request) *web.Response {
		req, err := r.JSON[echoRequest]()
		if err != nil {
			return web.Abort(http.StatusBadRequest)
		}
		return web.JSON(req)
	})

	for i := range fillerRoutes / 3 {
		route.Get(fmt.Sprintf("/api/v1/segment%d/{id}", i), func(r *web.Request) *web.Response {
			return web.JSON(idResult{ID: r.PathValue("id")})
		})
		route.Get(fmt.Sprintf("/api/v1/segment%d/{id}/detail", i), func(r *web.Request) *web.Response {
			return web.JSON(idResult{ID: r.PathValue("id")})
		})
		route.Get(fmt.Sprintf("/api/v1/static%d/leaf", i), func(*web.Request) *web.Response {
			return web.JSON(idResult{ID: ""})
		})
	}
}
