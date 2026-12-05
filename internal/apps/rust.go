package apps

func init() {
	register("goichi-rs", rustApp("goichi-rs"))
	register("axum", rustApp("axum"))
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
