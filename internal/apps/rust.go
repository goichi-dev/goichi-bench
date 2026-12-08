package apps

func init() {
	registerVariant("goichi-rs", rustApp("goichi-rs"))
	registerVariant("axum", rustApp("axum"))
	registerVariant("actix", rustApp("actix"))
	registerVariant("laravel-rs", rustApp("laravel-rs"))
	registerVariant("laravel-rs-bare", rustApp("laravel-rs-bare"))
}

// RustBinary is the Cargo binary under rust/ that serves the Rust frameworks.
const RustBinary = "bench-rs"

func rustApp(name string) Builder {
	return func() *App {
		return &App{
			Name:     name,
			Kind:     KindOpaque,
			Stack:    "hyper",
			External: RustBinary,
		}
	}
}
