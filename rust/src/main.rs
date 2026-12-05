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

    let runtime = tokio::runtime::Builder::new_multi_thread()
        .worker_threads(args.threads.max(1))
        .enable_io()
        .build()
        .unwrap_or_else(|err| {
            eprintln!("bench-rs: {err}");
            process::exit(1);
        });

    let result = runtime.block_on(async move {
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
                "unknown framework {other:?} (have goichi-rs, axum)"
            ))),
        }
    });
    if let Err(err) = result {
        eprintln!("bench-rs: {err}");
        process::exit(1);
    }
}
