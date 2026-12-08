use std::{env, process};

use serde::{Deserialize, Serialize};

const FILLER_ROUTES: usize = 150;

#[derive(Serialize)]
struct IdResult {
    id: String,
}

#[derive(Serialize)]
struct ParamsResult {
    user: String,
    post: String,
    comment: String,
}

#[derive(Serialize)]
struct User {
    id: i64,
    name: &'static str,
    email: &'static str,
    active: bool,
    balance: f64,
    tags: [&'static str; 3],
}

const SAMPLE_USER: User = User {
    id: 1,
    name: "Somchai Jaidee",
    email: "somchai@example.com",
    active: true,
    balance: 1234.56,
    tags: ["staff", "verified", "th"],
};

#[derive(Serialize, Deserialize)]
struct EchoRequest {
    name: String,
    email: String,
    age: i64,
}

fn filler_paths(param: fn(&str) -> String) -> Vec<String> {
    let mut out = Vec::with_capacity(FILLER_ROUTES);
    for i in 0..FILLER_ROUTES / 3 {
        out.push(format!("/api/v1/segment{i}/{}", param("id")));
        out.push(format!("/api/v1/segment{i}/{}/detail", param("id")));
        out.push(format!("/api/v1/static{i}/leaf"));
    }
    out
}

mod goichi_app {
    use goichi::{App, Context, Response, Result};

    use super::*;

    async fn id(c: Context) -> Result<Response> {
        c.json(&IdResult {
            id: c.param("id").unwrap_or_default(),
        })
    }

    pub fn build() -> App {
        let mut app = App::new();
        app.get("/ping", |c: Context| async move { c.text("pong") })
            .get("/user/:id", id)
            .get(
                "/user/:id/posts/:pid/comments/:cid",
                |c: Context| async move {
                    c.json(&ParamsResult {
                        user: c.param("id").unwrap_or_default(),
                        post: c.param("pid").unwrap_or_default(),
                        comment: c.param("cid").unwrap_or_default(),
                    })
                },
            )
            .get("/json", |c: Context| async move { c.json(&SAMPLE_USER) })
            .post("/echo", |mut c: Context| async move {
                let req: EchoRequest = c.bind_json().await?;
                c.json(&req)
            });
        for path in filler_paths(|name| format!(":{name}")) {
            app.get(&path, id);
        }
        app
    }
}

mod axum_app {
    use axum::{Json, Router, extract::Path, routing::get, routing::post};

    use super::*;

    async fn id(Path(id): Path<String>) -> Json<IdResult> {
        Json(IdResult { id })
    }

    pub fn build() -> Router {
        let mut router = Router::new()
            .route("/ping", get(|| async { "pong" }))
            .route("/user/{id}", get(id))
            .route(
                "/user/{id}/posts/{pid}/comments/{cid}",
                get(
                    |Path((user, post, comment)): Path<(String, String, String)>| async move {
                        Json(ParamsResult {
                            user,
                            post,
                            comment,
                        })
                    },
                ),
            )
            .route("/json", get(|| async { Json(SAMPLE_USER) }))
            .route(
                "/echo",
                post(|Json(req): Json<EchoRequest>| async move { Json(req) }),
            );
        for path in filler_paths(|name| format!("{{{name}}}")) {
            router = router.route(&path, get(id));
        }
        router
    }
}

mod actix_app {
    use actix_web::{App, HttpResponse, web};

    use super::*;

    async fn id(path: web::Path<String>) -> web::Json<IdResult> {
        web::Json(IdResult {
            id: path.into_inner(),
        })
    }

    async fn params(path: web::Path<(String, String, String)>) -> web::Json<ParamsResult> {
        let (user, post, comment) = path.into_inner();
        web::Json(ParamsResult {
            user,
            post,
            comment,
        })
    }

    pub fn configure(cfg: &mut web::ServiceConfig) {
        cfg.route(
            "/ping",
            web::get().to(|| async { HttpResponse::Ok().body("pong") }),
        )
        .route("/user/{id}", web::get().to(id))
        .route(
            "/user/{id}/posts/{pid}/comments/{cid}",
            web::get().to(params),
        )
        .route("/json", web::get().to(|| async { web::Json(SAMPLE_USER) }))
        .route(
            "/echo",
            web::post().to(|req: web::Json<EchoRequest>| async move { req }),
        );
        for path in filler_paths(|name| format!("{{{name}}}")) {
            cfg.route(&path, web::get().to(id));
        }
    }

    pub fn serve(addr: &str, threads: usize) -> std::io::Result<()> {
        let addr = addr.to_owned();
        actix_web::rt::System::new().block_on(async move {
            actix_web::HttpServer::new(|| App::new().configure(configure))
                .workers(threads)
                .bind(addr)?
                .run()
                .await
        })
    }
}

mod laravel_app {
    use laravel::Application;
    use laravel::http::MiddlewareGroup;
    use laravel::prelude::{Json, Params, Request, Router};

    use super::*;

    #[laravel::input]
    struct EchoInput {
        name: String,
        email: String,
        age: i64,
    }

    async fn id(Params(id): Params<String>) -> Json<IdResult> {
        Json(IdResult { id })
    }

    fn routes(route: &mut Router) {
        route.get("/ping", async || "pong");
        route.get("/user/{id}", id);
        route.get(
            "/user/{id}/posts/{pid}/comments/{cid}",
            async |Params((user, post, comment)): Params<(String, String, String)>| {
                Json(ParamsResult {
                    user,
                    post,
                    comment,
                })
            },
        );
        route.get("/json", async || Json(SAMPLE_USER));
        route.post(
            "/echo",
            async |request: Request| -> laravel::Result<Json<EchoRequest>> {
                let input: EchoInput = request.parse()?;
                Ok(Json(EchoRequest {
                    name: input.name,
                    email: input.email,
                    age: input.age,
                }))
            },
        );
        for path in filler_paths(|name| format!("{{{name}}}")) {
            route.get(&path, id);
        }
    }

    /// Builds Laravel for Rust as an API application. `laravel-rs` registers
    /// the routes as API routes at the root, behind Laravel's default global
    /// and API middleware; `laravel-rs-bare` registers them without a group and
    /// empties the global middleware. Both log nothing, as no other framework
    /// here writes a line per request, and name the address served in
    /// `APP_URL`, as a deployed application does.
    pub fn build(bare: bool, addr: &str) -> Application {
        let app = Application::configure()
            .with_envs([
                ("APP_ENV", "production".to_owned()),
                ("APP_DEBUG", "false".to_owned()),
                ("APP_URL", format!("http://{addr}")),
            ])
            .with_config(|config, _| config.logging.channels.clear());
        let app = if bare {
            app.with_routing(|routing, _| {
                routing.routes(routes);
            })
            .with_middleware(|middleware, _| {
                middleware.global = MiddlewareGroup::default();
            })
        } else {
            app.with_routing(|routing, _| {
                routing.api_prefix("/").api(routes);
            })
        };
        app.create()
    }
}

struct Args {
    framework: String,
    addr: String,
    threads: usize,
}

fn parse_args() -> Result<Args, String> {
    let mut args = Args {
        framework: String::new(),
        addr: "127.0.0.1:18080".into(),
        threads: 1,
    };
    let mut it = env::args().skip(1);
    while let Some(flag) = it.next() {
        let value = it.next().ok_or_else(|| format!("{flag} needs a value"))?;
        match flag.as_str() {
            "-framework" => args.framework = value,
            "-addr" => args.addr = value,
            "-threads" => {
                args.threads = value
                    .parse()
                    .map_err(|_| format!("bad -threads {value:?}"))?
            }
            _ => return Err(format!("unknown flag {flag}")),
        }
    }
    Ok(args)
}

fn main() {
    let args = parse_args().unwrap_or_else(|err| {
        eprintln!("bench-rs: {err}");
        process::exit(2);
    });

    if args.framework == "actix" {
        if let Err(err) = actix_app::serve(&args.addr, args.threads.max(1)) {
            eprintln!("bench-rs: {err}");
            process::exit(1);
        }
        return;
    }

    let laravel = args.framework.starts_with("laravel-rs");
    let mut builder = tokio::runtime::Builder::new_multi_thread();
    builder.worker_threads(args.threads.max(1));
    if laravel {
        builder.enable_all();
    } else {
        builder.enable_io();
    }
    let runtime = builder.build().unwrap_or_else(|err| {
        eprintln!("bench-rs: {err}");
        process::exit(1);
    });

    let result = runtime.block_on(async move {
        if laravel {
            let bare = match args.framework.as_str() {
                "laravel-rs" => false,
                "laravel-rs-bare" => true,
                other => {
                    return Err(std::io::Error::other(format!(
                        "unknown framework {other:?}"
                    )));
                }
            };
            return laravel_app::build(bare, &args.addr).serve(&args.addr).await;
        }
        let listener = tokio::net::TcpListener::bind(&args.addr).await?;
        match args.framework.as_str() {
            "goichi-rs" => goichi_app::build().serve(listener).await,
            "axum" => {
                use axum::serve::ListenerExt;
                let listener = listener.tap_io(|tcp| {
                    let _ = tcp.set_nodelay(true);
                });
                axum::serve(listener, axum_app::build()).await
            }
            other => Err(std::io::Error::other(format!(
                "unknown framework {other:?} (have goichi-rs, axum, actix, laravel-rs, laravel-rs-bare)"
            ))),
        }
    });
    if let Err(err) = result {
        eprintln!("bench-rs: {err}");
        process::exit(1);
    }
}
