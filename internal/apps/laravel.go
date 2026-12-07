package apps

func init() {
	register("laravel", laravelApp("laravel"))
	registerVariant("laravel-bare", laravelApp("laravel-bare"))
}

// LaravelBinary is the binary built from the laravel/ module that serves
// Laravel for Go. It needs a newer Go than this module, so it is built on its
// own and measured over HTTP only, like the Rust frameworks.
const LaravelBinary = "bench-laravel"

func laravelApp(name string) Builder {
	return func() *App {
		return &App{
			Name:     name,
			Kind:     KindOpaque,
			Stack:    "net/http",
			External: LaravelBinary,
		}
	}
}
