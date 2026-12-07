package apps

func init() {
	registerVariant("goichi-rs", rustApp("goichi-rs"))
	registerVariant("axum", rustApp("axum"))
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
