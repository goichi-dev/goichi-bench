package apps

import (
	"github.com/goichi-dev/goichi"
	"github.com/goichi-dev/goichi/core"
)

// gx-typed serves the same routes as "goichi" with typed handlers
// (goichi.Get, goichi.Post), so the two show what the typed form costs per
// request. POST /echo answers 200 through goichi.Reply, as the gate expects.
func init() { registerVariant("gx-typed", buildGoichiTyped) }

type typedID struct {
	ID string `param:"id"`
}

type typedParams struct {
	User    string `param:"id"`
	Post    string `param:"pid"`
	Comment string `param:"cid"`
}

func buildGoichiTyped() *App {
	show := false
	app := goichi.New(goichi.Config{
		Server: goichi.ServerConfig{AppName: "bench", ShowStartup: &show},
	})

	goichi.Get(app, "/ping", func(c *core.Context, _ struct{}) (string, error) {
		return "pong", nil
	})
	goichi.Get(app, "/user/:id", func(c *core.Context, in typedID) (IDResult, error) {
		return IDResult(in), nil
	})
	goichi.Get(app, "/user/:id/posts/:pid/comments/:cid", func(c *core.Context, in typedParams) (ParamsResult, error) {
		return ParamsResult(in), nil
	})
	goichi.Get(app, "/json", func(c *core.Context, _ struct{}) (User, error) {
		return SampleUser, nil
	})
	goichi.Post(app, "/echo", func(c *core.Context, in EchoRequest) (goichi.Reply[EchoRequest], error) {
		return goichi.Reply[EchoRequest]{Status: 200, Body: in}, nil
	})
	for _, p := range fillerPaths(colonParam) {
		goichi.Get(app, p, func(c *core.Context, in typedID) (IDResult, error) {
			return IDResult(in), nil
		})
	}

	return &App{
		Name:     "gx-typed",
		Kind:     KindFastHTTP,
		Stack:    "fasthttp",
		FastHTTP: app.Router.HandleRequest,
		Listen:   app.Listen,
	}
}
