# goichi-bench

REST benchmark for [goichi](https://github.com/goichi-dev/goichi), measured
against **fiber**, **atreugo**, **gin** and **Laravel for Go** on identical
routes (**echo** and **chi** keep their adapters and are measured when named)
— and the regression gate that says whether a change to goichi cost
anything. Its Rust counterpart, [goichi-rs](https://github.com/goichi-dev/goichi-rs),
is measured on the same routes against **axum**.

This repository exists because a framework that calls itself high-performance
owes the reader numbers, and because the numbers have to be reproducible by
somebody who does not trust the author.

> Only the REST/HTTP surface is measured. goichi's WebSocket, GraphQL, gRPC and
> MQTT protocols are out of scope here.

## What is measured

Six scenarios, issued identically to every framework:

| scenario | request | what it exercises |
|---|---|---|
| `static` | `GET /ping` | dispatch with no parameters, plain-text body |
| `param` | `GET /user/:id` | one captured parameter, JSON body |
| `params3` | `GET /user/:id/posts/:pid/comments/:cid` | deep tree walk, three captures |
| `json` | `GET /json` | serialising a fixed six-field struct |
| `post` | `POST /echo` | binding a JSON request body, then writing it back |
| `many` | `GET /api/v1/segment42/:id/detail` | matching inside a 150-route table |

Two phases produce two kinds of number:

- **HTTP phase** — a real server on loopback TCP, driven by a fasthttp load
  generator: throughput, latency percentiles, and **server CPU time per
  request**.
- **In-process phase** — the framework's own handler called directly, with no
  sockets: **nanoseconds and heap allocations per request**.

## Results

Measured 2026-12-07 on a Linux server, Rocky Linux 10.2: a dual Xeon Gold 6138
(2 × 20 cores, 80 threads) and 256 GB of RAM (128 GB per NUMA node), with the
governor at `performance`. The run was pinned
with `taskset` to four physical cores on one NUMA node, two for the server and
two for the load generator (`GOMAXPROCS=2` each). Every HTTP scenario ran over
loopback with 64 concurrent connections: a 2 s warm-up that is discarded, then a
5 s measured window, three times, keeping the median. These are the tool's
defaults, and every published run on this host used them:

```bash
taskset -c 33,35,37,39 go run ./cmd/goichi-bench -frameworks atreugo,fiber,goichi,gin,laravel,laravel-bare -out results/latest.json
```

Go 1.27.3 for every framework. goichi v0.7.0, fiber v3.4.0, atreugo v11.13.2
(all three on fasthttp v1.81.0), gin v1.12.0, Laravel for Go v0.2.0. Raw run:
[`results/r640-go1.27-v0.7.0.json`](results/r640-go1.27-v0.7.0.json). The
same frameworks without Laravel, plus echo and chi, measured an hour earlier on
Go 1.26.4, are in [`results/r640-v0.7.0.json`](results/r640-v0.7.0.json); see
[Go 1.26 to Go 1.27](#go-126-to-go-127) for why the two are not compared as if
only the frameworks differed.

The module now pins goichi v0.33.0. v0.8.0 and v0.9.0 added APIs (cookies,
files, redirects, server-sent events, `App.Test`) and v0.9.1 only updated a
dependency of the MQTT client; none of them changed the request path these
scenarios take. v0.10.0 and v0.11.0 add one field assignment and a
route-pattern wrapper (about 6 ns) to that path, and v0.12.0 changes it only
by moving every fasthttp framework here to fasthttp v1.82.0. v0.13.0 to v0.16.0
add a deferred check to the router's error path and make `Context.JSON`
reset the body before writing it, and v0.17.0 only adds sessions and uploads,
which no scenario uses. v0.18.0 adds one field assignment to that path and
changes CORS and the `Timeout` middleware, which no scenario uses. v0.19.0
leaves that path alone but no longer sends `Server: fasthttp`, so its responses
are 18 bytes shorter. v0.20.0 adds one boolean to
`Context`, cleared with the rest of it, and changes only how a request that
cannot be read is answered. v0.21.0 adds one pointer to `Context` and a nil
check when the router releases it; `Bind` reads the body in the branch that
uses it, and its other changes (`WrapHTTP`, the request context, multipart
bodies) are on paths no scenario takes. v0.26.0 copies one more string into
`Context` and otherwise changes middleware no scenario of the tables uses. v0.27.0
changes how a refused request is answered, and otherwise the same middleware, the
proxy and shutdown, which no scenario of the tables uses. v0.27.1 adds about 5 ns to
`Context.JSON`, for the sake of `Timeout`, and no allocation. v0.27.2
changes what is logged about an address, not the request path. v0.28.0 adds
Cloudflare Workers and an option, and leaves that path alone. v0.28.1 changes
checks of `Validate`, which no scenario uses. v0.29.0 changes rate limits, `Compress`, the
API reference and Workers, and leaves that path alone. v0.30.0 to v0.30.2 change
Workers and `JWT` and add Web Push, and leave it alone too. v0.31.0 adds a request log, which no
scenario uses, and moves every fasthttp framework here to fasthttp v1.85.0. v0.32.0 makes that log cheaper and
changes CORS, unknown paths and refused requests, which no scenario uses. v0.33.0 changes the API reference only. The other frameworks are newer here than in the
tables too (fiber v3.8.0, gin v1.13.0, Laravel for Go v0.7.0): new tables follow. Reruns
of the same six frameworks with goichi
v0.9.1, v0.11.0, v0.16.0, v0.21.0 and v0.28.0, and of four of them with v0.25.0, agree
with the v0.7.0 tables, so they stand,
and fasthttp v1.82.0, goichi v0.16.0 and goichi v0.21.0 were measured on their own:

- goichi v0.9.1 (2026-12-09,
  [`results/r640-go1.27-v0.9.1.json`](results/r640-go1.27-v0.9.1.json)):
  server CPU per request moved by at most 4% for every framework and scenario
  except goichi on `post` (+7%) and fiber on `many` (+9%, with fiber
  unchanged), which is within the spread of a single run.
- goichi v0.11.0 (2026-12-10,
  [`results/r640-go1.27-v0.11.0.json`](results/r640-go1.27-v0.11.0.json)):
  server CPU per request is within 3% of the v0.7.0 table for every framework
  and scenario. goichi served 2–10% more requests than in the v0.9.1 rerun,
  but fiber, unchanged, gained 0.5–9% in the same run while gin and Laravel
  for Go stayed within 1.6%, so the gain belongs to the fasthttp group's
  run-to-run drift, not to goichi. In-process, goichi's allocations are
  unchanged on every scenario.
- fasthttp v1.82.0 against v1.81.0 (2026-12-10,
  [`results/ab-fasthttp-v1.81.0-v1.82.0/`](results/ab-fasthttp-v1.81.0-v1.82.0/)):
  the same build of goichi v0.11.0 on Go 1.27.4 with one fasthttp or the
  other, alternated three times each with gin as the control; the files do not
  record the fasthttp version, so it is in each file's name. gin moved by at
  most 0.5% on any scenario. On v1.82.0 atreugo used 0.5–2.2% less server CPU
  per request on five scenarios; fiber 1.0–2.2% less on `static`, `param` and
  `params3` and 0.2–1.4% more on the other three; goichi 1.1–1.5% less on
  `param`, `params3` and `json`, within 0.2% on `static` and `many`, and 2.6%
  more on `post`, where all three pairs agreed (+1.7% to +3.3%). What v1.82.0
  changed on a POST's path, multipart boundary parsing and pre-reading, stops
  at its first check for a JSON body, and atreugo and fiber moved by 0.2% and
  0.5% on `post`, so the cause is not identified; it is 0.4 µs per request.
  Throughput moved within 3% either way.
- goichi v0.16.0 against v0.12.0 (2026-12-11,
  [`results/ab-v0.12.0-v0.16.0/`](results/ab-v0.12.0-v0.16.0/)): Go 1.27.5,
  goichi, fiber and gin, alternated as v0.12.0, v0.16.0, v0.16.0, v0.12.0,
  v0.12.0. A run was dropped whenever the host got busy during it: the first
  v0.16.0 run was repeated after an image build overlapped it, and a sixth run,
  v0.16.0, was dropped all three times it was tried because of short load
  spikes, so v0.16.0 has two runs and v0.12.0 three. The controls moved too: gin used 0.6–1.8% less
  server CPU per request in the v0.16.0 runs and fiber 1.4% less to 3.2% more,
  with fiber unchanged. goichi used 0.6% less to 3.9% more; against fiber, the
  other fasthttp framework in the same runs, that is between 2.0% less and 2.6%
  more on every scenario, and `post`, the largest raw change (+3.9%), is 0.7%
  above fiber's own +3.2%. No change attributable to goichi is visible; on a
  laptop, the router's request path measured 1–2 ns slower with the same
  allocations, which is below what these runs can resolve.
- goichi v0.16.0, all six frameworks (2026-12-12, two runs,
  [`results/r640-go1.27-v0.16.0-1.json`](results/r640-go1.27-v0.16.0-1.json) and
  [`-2.json`](results/r640-go1.27-v0.16.0-2.json)): Go 1.27.5 and fasthttp
  v1.82.0; a third run was dropped because the host got busy during it. The mean
  server CPU per request is within 4% of the v0.7.0 table for every framework
  and scenario (goichi 1.7% less to 2.4% more). In-process, goichi takes 4–11%
  longer than in the v0.7.0 and v0.11.0 runs with the same allocations, while
  fiber and gin did not move. That comes from fasthttp v1.82.0, not from goichi:
  its `ResponseHeader.SetCanonical` now also checks the header name, and goichi's
  default `SecurityHeaders` calls it three times per request. It is about 0.1 µs
  per request on this host and does not show over HTTP.
- goichi v0.21.0 against v0.20.0 (2026-12-15,
  [`results/ab-v0.20.0-v0.21.0/`](results/ab-v0.20.0-v0.21.0/)): Go 1.27.5,
  goichi alone over HTTP, alternated as v0.20.0, v0.21.0, v0.21.0, v0.20.0,
  v0.20.0, v0.21.0; no run was dropped. A CI job of another project on the host
  used up to 1.4 cores for about a minute during the third v0.20.0 run, whose
  figures match the other two. On five scenarios the mean server CPU per request
  moved by 0.9% or less (`param` +0.1%, `params3` +0.8%, `json` −0.2%, `post`
  −0.9%, `many` −0.4%). On `static` all three v0.21.0 runs used more than all
  three v0.20.0 runs: 12.84–13.11 µs against 12.68–12.79 µs, +2.3% or 0.3 µs,
  and 2.8% fewer requests. These runs had no control framework, and in-process
  `static` takes 32 ns longer than in the v0.16.0 runs, a tenth of that gap, so
  the cause is not identified.
- goichi v0.21.0, the five default frameworks (2026-12-15,
  [`results/r640-go1.27-v0.21.0.json`](results/r640-go1.27-v0.21.0.json)): Go
  1.27.5. Server CPU per request is within 2.5% of the v0.7.0 table for
  atreugo, fiber, gin and Laravel for Go on every scenario, and goichi uses 0.3%
  less to 4.3% more (`static` +3.9%, `post` +4.3%), the largest change in this
  run. In-process, goichi's allocations are unchanged on every scenario.
- goichi v0.22.2 against v0.21.0 (2026-12-21,
  [`results/ab-v0.21.0-v0.22.2/`](results/ab-v0.21.0-v0.22.2/)): Go 1.27.5,
  goichi, fiber and gin, alternated as v0.21.0, v0.22.2, v0.22.2, v0.21.0,
  v0.21.0, v0.22.2. v0.22.2 requires fasthttp v1.83.0, so fiber ran on it too
  in those runs; the v0.21.0 runs used v1.82.0. The first v0.21.0 and the first
  v0.22.2 run were repeated after another process on the host used 1–1.3 cores
  during them. Server CPU per request moved by 0.4% or less for gin, and by
  1.1% or less for fiber except `post` (−3.1%). goichi moved by 1.7% or less on
  `param`, `params3`, `json` and `many`. On `static` all three v0.22.2 runs used
  more than all three v0.21.0 runs: 13.18–13.27 µs against 12.86–13.01 µs,
  +2.5% or 0.3 µs, while fiber moved by 0.4%. In-process `static` did not move
  (932 and 934 ns), and the request-context change in v0.22.2 touches only
  streamed and hijacked requests, so the cause is not identified. On `post`
  goichi used 6.0% more (17.42–19.19 µs against 16.94–17.43 µs), and in-process
  `post` takes 6.8% longer (3038–3052 ns against 2852–2896 ns) with the same
  allocations. That is `Bind`: since v0.22.2 it keeps fields tagged query,
  param or header out of a JSON body (GHSA-g849-xrvh-9c3r) and looks the struct
  type up twice per call, about 36 ns on a laptop, which explains part of the
  gap. fiber's `static` throughput fell 9% with unchanged server CPU per
  request, so throughput is not compared in this run.
- goichi typed handlers (2026-12-22,
  [`results/typed-ae70989/`](results/typed-ae70989/)): Go 1.27.5, goichi
  master ae70989 (the v0.24.0 candidate), `gx-typed` on the same commit and
  fiber, six runs alternated as goichi, gx-typed, fiber and gx-typed, goichi,
  fiber. Server CPU per request, median of the six runs, against `goichi`:
  `gx-typed` costs 7.5% more on `param` (14.81 µs against 13.78) and 7.6% more
  on `params3`, 3.9% on `many`, 1.6% on `static` and 0.7% on `json`, and 1.8%
  less on `post`. In-process, binding the route parameters adds one allocation
  on `param`, `params3` and `many` (`param` 1583 ns and 3 allocations against
  1264 ns and 2). Against fiber, goichi uses 0.4% to 18.9% less on every
  scenario but `static`, where it uses 9.6% more (12.73 µs against 11.61): the
  default middleware, which fiber does not run, costs that much on a request
  that does nothing else. Next to the v0.22.2 runs, goichi's `static` fell from
  13.18–13.27 µs to 12.59–12.95 µs.
- goichi v0.25.0 against atreugo, fiber and gin (2026-12-24, ten runs,
  [`results/r640-go1.27-v0.25.0/`](results/r640-go1.27-v0.25.0/)): Go 1.27.5 and
  fasthttp v1.84.0, goichi at commit 6c08529, which differs from the v0.25.0 tag
  only in comments and documents; the files record it as `(devel)`. The order of
  the frameworks rotated by one from run to run, and `gx-typed` ran too. No request
  failed. One run was repeated because a video render overlapped it. Other work
  loaded the host during runs 1 to 5 and cut single results by up to half, so
  the comparison uses the median of runs 6 to 10, each framework against goichi
  in the same run. goichi serves as many requests as fiber on `static` and 2.5%
  (`param`) to 15.3% (`many`) more on the rest, 1.3–8.6% more than atreugo and
  56–74% more than gin. Its server CPU per request is 2.8–20.0% below fiber's
  and 2.9–9.9% below atreugo's on five scenarios, and on `static` 7.4% and 8.0%
  above them; it is 49–55% below gin's. `gx-typed` costs 1–7% more CPU than
  `goichi`. Over all ten runs the median server CPU per request is within 5% of the
  v0.7.0 table for every framework and scenario.
- goichi v0.28.0, all six frameworks (2026-12-28, six runs,
  [`results/r640-go1.27-v0.28.0/`](results/r640-go1.27-v0.28.0/)): Go 1.27.5 and
  fasthttp v1.84.0, by day on a quiet host, with the order of the frameworks rotated by
  one from run to run. No request failed. Other work loaded the host for part of the
  second run and cut single results by up to 57%, so the figures are medians of the six
  runs. Server CPU per request is within 5% of the v0.7.0 table for every framework and
  scenario, and for goichi within 1% on five of them; on `post` goichi uses 4.9% less
  (15.53 µs against 16.33), as in the v0.25.0 runs, and in-process `post` takes 26% less
  time with 4 allocations instead of 5. Each framework against goichi in the same run:
  goichi serves 1.5% (`static`) to 16.4% (`many`) more requests than fiber, 1.8–6.4% more
  than atreugo and 58–78% more than gin. Its server CPU per request is 3.0–20.2% below
  fiber's and 2.5–8.8% below atreugo's on five scenarios, and on `static` 7.5% and 9.0%
  above them; it is 50–55% below gin's.

![HTTP throughput](docs/throughput.svg)

Requests per second, median of three measured windows, every framework passing
the correctness gate with zero errors (`laravel-bare` is Laravel for Go with no
middleware; see [Laravel for Go](#laravel-for-go)):

| scenario | atreugo | fiber | goichi | gin | laravel | laravel-bare |
|---|---|---|---|---|---|---|
| `static` | 104,450 | 101,710 | **107,076** | 66,677 | 28,322 | 36,064 |
| `param` | 96,447 | 98,686 | **99,521** | 61,936 | 25,824 | 32,368 |
| `params3` | 88,602 | 94,122 | **95,332** | 60,482 | 25,541 | 31,851 |
| `json` | 88,003 | 89,239 | **93,350** | 57,713 | 25,119 | 31,274 |
| `post` | 82,361 | 81,537 | **86,200** | 49,735 | 16,885 | 20,102 |
| `many` | 97,373 | 85,899 | **97,925** | 61,645 | 24,845 | 32,128 |

The frameworks separate by HTTP stack first: atreugo, fiber and goichi sit on
fasthttp, gin and Laravel for Go on `net/http`. Within the fasthttp group goichi
serves the most requests on all six scenarios for the first time. Against
fiber it is 0.8% and 1.3% ahead on `param` and `params3`, which is inside the
run-to-run drift measured below, so those are ties; it is 4.6–5.7% ahead on
`static`, `json` and `post`, and 14.0% ahead on `many`, the 150-route table.
Against atreugo it is level on `many` and `static` and 3–8% ahead on the rest.
goichi is 58–73% above gin, a lead that belongs mostly to fasthttp, and 3.7–5.1
times Laravel for Go.

![Server CPU per request](docs/server-cpu.svg)

Throughput on loopback is bounded by the socket as much as by the framework, so
the server's own CPU time per request is the figure that keeps separating them
after the network path stops:

| µs of server CPU per request | `static` | `param` | `params3` | `json` | `post` | `many` |
|---|---|---|---|---|---|---|
| atreugo | 11.3 | 13.5 | 15.0 | 15.3 | 16.9 | 13.7 |
| fiber | 11.4 | 13.4 | 14.5 | 15.6 | 17.9 | 16.5 |
| **goichi** | **12.5** | **13.5** | **14.1** | **14.4** | **16.3** | **13.8** |
| gin | 24.9 | 27.2 | 28.1 | 29.4 | 35.1 | 27.2 |
| laravel | 64.6 | 71.2 | 71.9 | 73.1 | 110.8 | 74.2 |
| laravel-bare | 49.7 | 55.7 | 56.7 | 57.9 | 92.5 | 56.2 |

goichi uses the least CPU per request on `params3`, `json` and `post`, matches
fiber and atreugo on `param` and atreugo on `many`, and still costs about 1 µs
more than both on `static`.

### What Laravel for Go costs

Laravel for Go v0.2.0, as an API application with its default middleware, uses
2.2–3.2 times gin's CPU per request, and serves 56–66% fewer requests. Without
any middleware (`laravel-bare`) it still uses twice gin's CPU. These figures
were checked before they were published, because they are far from gin's
although both sit on `net/http`:

- Every response passes the same correctness gate, and the server reuses
  connections (keep-alive), so the load is the same shape as for every other
  framework.
- The server runs no background work: idle, it used no CPU over ten seconds,
  so nothing outside the requests is billed to them.
- A CPU profile of the default stack puts close to half of its request cost in
  `PreventRequestsDuringMaintenance`, which checks for a maintenance file on
  disk on every request, as Laravel does in PHP. That is the framework's
  default, so it is counted.
- Without middleware, each request still builds several contexts, a timer for
  the route timeout and a wrapped request and response, dozens of allocations
  where gin makes one. Under 64 concurrent connections on two cores the garbage
  collector pays for that, which in-process timing of one request at a time
  shows much less of.

Laravel for Go is a beta, and the gap describes v0.2.0, not the project's
future.

### Go 1.26 to Go 1.27

The run above and the Go 1.26.4 run in
[`results/r640-v0.7.0.json`](results/r640-v0.7.0.json) measured the same
versions of atreugo, fiber, goichi and gin an hour apart on the same host, so
the difference between them is mostly the toolchain. It did not move every
framework the same way. Server CPU per request, Go 1.27.3 against Go 1.26.4:

| | `static` | `param` | `params3` | `json` | `post` | `many` |
|---|---|---|---|---|---|---|
| atreugo | −1.0% | +6.4% | +8.0% | +10.6% | −11.3% | +6.6% |
| fiber | −2.7% | +3.0% | +3.2% | +6.1% | −9.6% | 0.0% |
| goichi | −2.3% | −2.1% | −0.7% | −0.9% | −10.1% | −4.3% |
| gin | +2.5% | +7.2% | +7.9% | +9.1% | −0.2% | +6.3% |

The same toolchain made one framework 11% cheaper on a scenario and another 11%
dearer on the next, which is why every framework in a run is built by the same
Go. Part of goichi's lead over fiber and atreugo in the tables above appeared
with Go 1.27: on Go 1.26.4 the three were level. These are two runs, one per
toolchain, so differences of a few percent between them are within drift.

### What v0.6.1 and v0.7.0 changed together

Between the v0.6.0 headline (2026-11-26) and the Go 1.26.4 run of v0.7.0
([`results/r640-v0.7.0.json`](results/r640-v0.7.0.json), same toolchain), goichi gained the
listener timeouts of v0.6.1 and the slimmer `SecurityHeaders` of v0.7.0, and
every fasthttp framework moved from fasthttp v1.80.0 to v1.81.0. goichi's
server CPU per request fell 5.9–8.2% on five scenarios. Over the same twelve
days the `net/http` frameworks, whose code did not change, rose 0.6–3.0%, and
atreugo and fiber, which changed only in fasthttp, rose 2.3–7.4%, so the drop
is goichi's own and the true gain is somewhat larger than the raw figure.

`post` is the exception: goichi +2.6%, atreugo +7.4%, fiber +5.7%, with p99
roughly doubling for goichi and atreugo. It moved for all three fasthttp
frameworks at once, so fasthttp v1.81.0 was measured against v1.80.0 on its
own: the same build otherwise, alternated twice each with gin as the control,
on 2026-12-07 with Go 1.26.4
([`results/ab-fasthttp-v1.80.0-v1.81.0/`](results/ab-fasthttp-v1.80.0-v1.81.0/);
the v1.80.0 runs were built through a `replace` directive, and the result files
do not record the fasthttp version, so it is in each file's name).
On `post` the version made no difference: fiber −0.5%, goichi −0.6%,
atreugo +3.3% server CPU per request, while gin moved by at most 0.7% on any
scenario. Its only change on the request path, the header-terminator check,
runs only when a request's headers arrive over more than one read, which the
load generator's requests never do. The rise is therefore the host between
2026-11-26 and 2026-12-07, not fasthttp and not goichi. The p99 doubling is
noise: within those four runs the same build's p99 on one scenario moved
between 2.1 ms and 4.9 ms from one run to the next. goichi's `many` came back
with a 13.4% spread, so its p99 jump is not a finding either.

```bash
go run ./cmd/compare -base results/r640-v0.6.0.json -new results/r640-v0.7.0.json
```

### Where goichi's gap to fiber comes from

goichi's router is not what puts it behind fiber. Two of its safe defaults are:
the 60 s read, 60 s write and 120 s idle timeouts that `Listen` sets, and the
`SecurityHeaders` middleware that `goichi.New` installs. To show this, three
variants serve goichi's router with those defaults taken away one at a time:

| variant | timeouts | default middleware (`Recover`, `SecurityHeaders`) | `Server` header |
|---|---|---|---|
| `goichi` | yes | yes | yes |
| `gx-notimeout` | — | yes | yes |
| `gx-nomw` | yes | — | yes |
| `gx-bare` | — | — | — |

They were measured on 2026-12-05 on the same host, twice, in opposite order:
[`results/goichi-variants/`](results/goichi-variants/). Server CPU per request,
mean of the two runs:

| µs server CPU/req | goichi | gx-notimeout | gx-nomw | gx-bare | fiber |
|---|---|---|---|---|---|
| `static` | 14.1 | 12.6 | 12.9 | **11.6** | 11.4 |
| `param` | 15.1 | 13.4 | 13.8 | **12.4** | 12.7 |
| `params3` | 15.6 | 14.0 | 14.6 | **12.7** | 13.7 |
| `json` | 16.2 | 14.4 | 15.1 | **13.1** | 14.2 |
| `post` | 18.2 | 16.9 | 17.6 | **15.7** | 19.4 |
| `many` | 15.1 | 13.6 | 14.2 | **12.3** | 15.9 |

- **The timeouts cost about 1.5 µs per request (≈10%).** With them set,
  fasthttp moves a socket deadline about three times per request; fiber sets
  no timeouts by default and so pays nothing, at the price of no protection
  against slow clients. goichi v0.6.1 keeps the timeouts and removes almost all
  of this cost; see [What v0.6.1 changed](#what-v061-changed).
- **`SecurityHeaders` costs about 1.0 µs (6–8%).** Six headers, one of them a
  120-byte `Content-Security-Policy`, are set on every response
  (560–680 ns in process) and then written. goichi v0.7.0 sends only the three
  a browser acts on over plain HTTP for a non-HTML body, which is every
  response in these scenarios. `Recover` costs a few nanoseconds;
  the `Server` header about 0.2 µs.
- **Without them, goichi matches or beats fiber**: level on `static` and
  `param`, 7–23% less CPU on `params3`, `json`, `post` and `many`.

The variants run in the same process model as every framework and pass the same
correctness gate. They are not part of the default run; name them to measure
them:

```bash
go run ./cmd/goichi-bench -frameworks goichi,gx-notimeout,gx-nomw,gx-bare,fiber -out results/variants.json
```

Four more variants serve the same routes behind one middleware, to compare
goichi versions rather than frameworks: `gx-cache` answers from `Cache`,
`gx-idempotency` sends a new `Idempotency-Key` with every request (it matters
for `post` only), `gx-timeout` runs the handler behind `Timeout`, and
`gx-session` loads a session and reads a value of it.

`gx-typed` serves the same routes with goichi's typed handlers (`goichi.Get`,
`goichi.Post`), which bind route parameters and the body through `Bind`, to show
what the typed form costs next to `c.Param` and `c.Bind` by hand (goichi
v0.23.0 and later). Measured on the benchmark host on 2026-12-22, see the
results list above.

```bash
go run ./cmd/goichi-bench -frameworks goichi,gx-typed -out results/typed.json
```

### Go and Rust: goichi, goichi-rs and axum

goichi-rs, the experimental Rust counterpart of goichi, measured on the same
host and the same routes against axum 0.8.9 and goichi v0.6.0 (Go). Each server
gets two cores: `GOMAXPROCS=2` for Go, two tokio worker threads for Rust.
goichi-rs installs the same security headers on every response that goichi does;
axum installs no middleware. rustc 1.100.1, Rust built with `lto = "thin"` and
`codegen-units = 1`. The three were measured four times on 2026-12-05 in a
different order each round:
[`results/ab-go-rust-c4b5074/`](results/ab-go-rust-c4b5074/). The figures are
the median of the rounds.

| scenario | req/s goichi | req/s goichi-rs | req/s axum | µs CPU/req goichi | goichi-rs | axum |
|---|---|---|---|---|---|---|
| `static` | 95,888 | 112,538 | 119,457 | 14.0 | 12.6 | 12.1 |
| `param` | 91,217 | 99,472 | 98,686 | 14.9 | 13.3 | 13.3 |
| `params3` | 88,546 | 91,817 | 85,717 | 15.4 | 14.3 | 15.6 |
| `json` | 87,800 | 100,864 | 97,157 | 15.9 | 13.2 | 13.5 |
| `post` | 75,898 | 85,383 | 81,367 | 18.8 | 15.6 | 17.0 |
| `many` | 88,371 | 94,145 | 94,722 | 15.4 | 13.8 | 13.8 |

goichi-rs spends 7–17% less server CPU per request than goichi on every
scenario. Against axum it is level on `param`, `json` and `many`, ahead on
`params3` (−8%) and `post` (−8%), and behind on `static` (+4%). Across the
rounds the CPU figures of a framework moved by at most 4.9% (goichi-rs), 6.5%
(goichi) and 8.0% (axum), so differences of a few percent between goichi-rs
and axum are ties. goichi-rs has no in-process figures: those time a handler
inside the Go runtime.

Round 4 measured goichi-rs last, and a video render started on the host in the
middle of it (load average 227): from `param` on, its throughput halved and its
server used under one core. Those goichi-rs figures are excluded; round 4 of
goichi and axum finished before the render started and is kept.

**What the router change did.** The first run on this host, with every
framework in one run, used goichi-rs `1038f22`:
[`results/r640-go-vs-rust-1038f22.json`](results/r640-go-vs-rust-1038f22.json).
It put goichi-rs 6% behind axum on `many` and behind goichi on `params3`.
goichi-rs `c4b5074` finds a literal path segment by binary search instead of
scanning its siblings, walks the path without collecting its segments, and
copies a parameter value once. axum, unchanged between the two runs, also
moved by 2–4%, so goichi-rs is compared against axum before and after:

| µs server CPU/req | goichi-rs `1038f22` | goichi-rs `c4b5074` | | against axum, before | after |
|---|---|---|---|---|---|
| `params3` | 16.5 | 14.3 | **−13.4%** | +1.0% | **−8.4%** |
| `many` | 15.2 | 13.8 | **−9.1%** | +6.1% | **−0.2%** |
| `json` | 13.9 | 13.2 | −5.5% | +3.3% | −2.3% |
| `param` | 13.9 | 13.3 | −4.3% | +1.3% | −0.2% |
| `post` | 16.1 | 15.6 | −3.1% | −7.0% | −8.2% |
| `static` | 12.8 | 12.6 | −1.4% | +2.0% | +3.7% |

The two scenarios the change was aimed at moved by 9 points (`params3`) and 6
points (`many`) against axum; the other four stayed within the noise.

### Rust against Rust: goichi-rs, axum and Laravel for Rust

goichi-rs `c4b5074`, axum 0.8.9 and Laravel for Rust 0.2.0 (`laravel-rs`, with
its default middleware, and `laravel-rs-bare`, with the global middleware
removed), all in one binary built by rustc 1.100.0, each server on two tokio
worker threads. Measured four times on 2026-12-08, in a different order each
round, with the host otherwise idle:
[`results/ab-rust-laravel-0.2.0/`](results/ab-rust-laravel-0.2.0/). The figures
are the median of the rounds; every response passed the correctness gate and
no request failed.

| scenario | req/s goichi-rs | req/s axum | req/s laravel-rs | req/s laravel-rs-bare | µs CPU/req goichi-rs | axum | laravel-rs | laravel-rs-bare |
|---|---|---|---|---|---|---|---|---|
| `static` | 111,939 | 97,202 | 68,802 | 71,900 | 12.6 | 13.4 | 24.5 | 23.0 |
| `param` | 98,514 | 91,484 | 64,497 | 68,405 | 13.5 | 14.5 | 26.5 | 24.7 |
| `params3` | 88,617 | 83,633 | 60,049 | 63,625 | 14.8 | 16.5 | 28.7 | 26.8 |
| `json` | 95,129 | 91,500 | 67,992 | 70,232 | 13.8 | 14.3 | 24.9 | 23.7 |
| `post` | 82,486 | 76,993 | 38,892 | 47,127 | 16.2 | 18.7 | 46.2 | 37.5 |
| `many` | 94,857 | 89,384 | 58,514 | 67,916 | 13.9 | 14.7 | 29.6 | 25.0 |

Across the rounds the CPU figures of a framework moved by at most 5.6%, so
differences under that are ties.

- **goichi-rs against axum:** 4–13% less server CPU per request. Only `json`
  (−4%) is within the noise. In the run of 2026-12-05 goichi-rs was 4% behind
  on `static`; here it is 6% ahead, with neither framework changed, which is
  the size of the host's drift between days.
- **Laravel for Rust:** 1.8–2.0 times goichi-rs's CPU per request on the GET
  scenarios, 2.1 times on `many` and 2.85 times on `post`; 1.7–2.5 times axum's,
  though it runs on axum. Removing the global middleware saves 5–7% on the GET
  scenarios and 16–19% on `post` and `many`. The rest is the kernel every
  request passes through and that cannot be removed: a request ID, a tracing
  span, a request context for the service container, the trusted-proxy check,
  the error boundary and the body-limit layer. `post` also pays for
  `request.parse()`, which checks the input against the struct and collects a
  message per wrong field, as Laravel's input does.
- The servers stayed within their two cores (1.3–1.8 cores busy), so no
  framework used CPU beyond its share.

Laravel for Rust is at 0.2 and the gap describes that version, not the
project's future.

### Rust against Rust: goichi-rs, axum and actix-web

goichi-rs 0.0.5 (from crates.io), axum 0.8.9 and actix-web 4.21.0 (`actix`),
in one binary built by rustc 1.100.0, each server on two worker threads. Measured
on 2026-12-09 in five rounds of 10 seconds per scenario, each round in a
different order, with the host otherwise idle; no round was discarded:
[`results/ab-rust-actix-0.0.5/`](results/ab-rust-actix-0.0.5/). The figures are
the median of the five rounds. Every response passed the correctness gate and no
request failed.

| scenario | req/s goichi-rs | req/s axum | req/s actix | µs CPU/req goichi-rs | axum | actix |
|---|---|---|---|---|---|---|
| `static` | 90,711 | 100,354 | 127,075 | 14.5 | 13.0 | 11.8 |
| `param` | 84,203 | 88,076 | 96,092 | 15.8 | 14.7 | 14.7 |
| `params3` | 80,653 | 81,833 | 72,974 | 16.8 | 16.8 | 21.8 |
| `json` | 86,964 | 90,371 | 107,059 | 15.3 | 14.5 | 13.2 |
| `post` | 80,852 | 74,434 | 82,941 | 17.5 | 19.6 | 17.5 |
| `many` | 85,877 | 86,666 | 7,669 | 15.7 | 15.3 | 254.9 |

Across the rounds the CPU figures of a framework moved by up to 9.7%, so
differences under that are ties.

- **actix against axum:** 9–11% less server CPU per request on `static`, `json`
  and `post`, a tie on `param`, and 30% more on `params3`.
- **actix on `many`:** 16 times the CPU of the other two, at 7.7k req/s. actix
  is given the same 150 filler routes, registered the same way, and answers
  correctly; it matches routes in the order they were registered, and the
  route asked for is near the end of the table. No framework here gets its
  routes rearranged for it.
- **goichi-rs against axum:** a tie on `param`, `params3`, `json` and `many`;
  goichi-rs costs 12% more on `static` and 11% less on `post`. These runs build
  every tokio runtime with `enable_all()`, since goichi-rs 0.0.4 and later need
  tokio's timers, where the runs above used `enable_io()`; with that and
  goichi-rs's connection limits added in 0.0.4, the two tables are not directly
  comparable.
- The servers stayed within their two cores (1.3–2.0 cores busy).

Rerun with goichi-rs 0.0.9 on 2026-12-15, rustc 1.100.1, with goichi v0.21.0
in the same runs as the Go reference: four rounds of 10 seconds per scenario,
each round in a different order, no round discarded:
[`results/ab-rust-0.0.9/`](results/ab-rust-0.0.9/). Medians of the four
rounds; every response passed the correctness gate and no request failed.

| scenario | req/s goichi | req/s goichi-rs | req/s axum | req/s actix | µs CPU/req goichi | goichi-rs | axum | actix |
|---|---|---|---|---|---|---|---|---|
| `static` | 102,529 | 94,173 | 100,030 | 125,371 | 12.9 | 14.1 | 13.2 | 11.9 |
| `param` | 96,469 | 90,053 | 92,450 | 97,875 | 13.8 | 14.6 | 14.2 | 14.3 |
| `params3` | 93,889 | 84,041 | 84,845 | 74,079 | 14.2 | 15.9 | 16.1 | 21.3 |
| `json` | 90,871 | 90,175 | 94,390 | 110,579 | 14.9 | 14.7 | 13.8 | 12.9 |
| `post` | 83,824 | 81,581 | 79,027 | 86,535 | 17.0 | 16.9 | 18.0 | 16.7 |
| `many` | 94,901 | 87,733 | 90,762 | 7,693 | 14.0 | 15.1 | 14.5 | 254.0 |

goichi-rs's CPU figures moved by up to 9.1% across the rounds, the others' by up
to 3.9%. Against axum, goichi-rs is within 4% on `param`, `params3` and `many`,
costs 7% more on `static` and `json` and 6% less on `post`, all inside its own
spread. Against the 0.0.5 run all three Rust frameworks use less server CPU per
request: goichi-rs 3–8% on every scenario, axum 3–8% on all but `static`
(+1.5%), actix up to 5% on all but `static` (+0.8%), so most of goichi-rs's change belongs to the run, not
to goichi-rs. goichi, on fasthttp, uses the least CPU of the four on `param`,
`params3` and `many`.

### What v0.6.1 changed

v0.6.1 stops handing the read, write and idle timeouts to fasthttp, which moved
a socket deadline around every read and write. A wrapper around the listener
enforces them instead, from one goroutine that checks the open connections
periodically. v0.6.0 and v0.6.1 were measured alternately, twice each, on
2026-12-07 on the host above, against `gx-notimeout` (goichi with no timeouts)
and fiber as the control:
[`results/ab-v0.6.0-v0.6.1/`](results/ab-v0.6.0-v0.6.1/). The figures are the
mean of the two runs of each. The v0.6.1 runs were built, before the tag
existed, from goichi's working tree through a `replace` directive, so their
result files record the goichi version as `v0.6.0`. That tree differs from the
v0.6.1 tag in one line: the tag restarts the write timeout on every write, the
measured tree once per response. Every response in these scenarios is written
in one write, so both take the same path here.

| scenario | v0.6.0 | v0.6.1 | | µs server CPU/req | | `gx-notimeout` CPU/req |
|---|---|---|---|---|---|---|
| `static` | 95,570 | 99,294 | +3.9% | 14.2 → 12.7 | **−10.6%** | 12.5 |
| `param` | 91,656 | 100,200 | +9.3% | 15.0 → 13.3 | **−11.3%** | 13.4 |
| `params3` | 86,144 | 94,994 | +10.3% | 16.0 → 14.1 | **−11.9%** | 13.9 |
| `json` | 85,952 | 93,302 | +8.6% | 16.2 → 14.5 | **−10.2%** | 14.4 |
| `post` | 79,166 | 84,295 | +6.5% | 18.3 → 16.8 | **−7.9%** | 16.6 |
| `many` | 89,480 | 99,064 | +10.7% | 15.3 → 13.6 | **−11.4%** | 13.5 |

The controls' server CPU per request moved by at most 2.9% between the v0.6.0
and v0.6.1 rounds, so goichi's 8–12% drop is the change: about 1.5 µs per
request, which leaves goichi within 2% of `gx-notimeout`. The timeouts now cost
almost nothing. Throughput moved less cleanly: the controls gained up to 4.6%
between the same rounds, so the `static` and `post` gains are partly drift,
while the 8.6–10.7% gains on the other four are not.

```bash
go run ./cmd/compare -base results/ab-v0.6.0-v0.6.1/v0.6.0-1.json -new results/ab-v0.6.0-v0.6.1/v0.6.1-1.json
```

### What v0.6.0 changed

v0.6.0 reuses each request's `Context` and keeps the path parameters in a
buffer inside it, instead of allocating a `Context` and a parameter map per
request. To keep the comparison inside one window, v0.5.1 and v0.6.0 were
measured alternately, twice each, against fiber, gin and chi as the control:
[`results/ab-v0.5.1-v0.6.0/`](results/ab-v0.5.1-v0.6.0/). The figures are the
mean of the two runs of each. The v0.6.0 runs were built, before the tag existed,
from goichi commit `3710af5` through a `replace` directive, whose code is
identical to the v0.6.0 tag; their result files therefore record the goichi
version as `v0.5.1`, the one named in `go.mod` at the time.

| scenario | v0.5.1 | v0.6.0 | | µs server CPU/req | allocs/op | B/op |
|---|---|---|---|---|---|---|
| `params3` | 87,595 | 92,083 | **+5.1%** | 16.3 → 15.2 | 5 → 2 | 448 → 80 |
| `param` | 90,709 | 94,020 | **+3.6%** | 15.6 → 14.7 | 5 → 2 | 400 → 32 |
| `many` | 89,742 | 92,676 | **+3.3%** | 15.8 → 15.0 | 5 → 2 | 416 → 48 |
| `json` | 88,431 | 89,322 | +1.0% | 15.8 → 15.7 | 3 → 2 | 117 → 97 |
| `post` | 82,087 | 82,641 | +0.7% | 17.8 → 17.7 | 6 → 5 | 173 → 141 |
| `static` | 98,116 | 97,541 | −0.6% | 13.9 → 14.0 | 2 → 1 | 37 → 5 |

The control frameworks moved by a median of 0.3% and at most 2.5%, so the three
routes that capture parameters gain for real, and so does their CPU time (5–7%
less per request). The other three lose one allocation each and are otherwise
unchanged. On `param` goichi now allocates exactly what fiber does: 2
allocations, 32 B.

```bash
go run ./cmd/compare -base results/ab-v0.5.1-v0.6.0/v0.5.1-1.json -new results/ab-v0.5.1-v0.6.0/v0.6.0-1.json
```

### What v0.5.1 changed

goichi installs a set of security headers on every response by default, and
v0.5.0 set them in a way that normalised each header name again on every
request. v0.5.1 prepares them once. A v0.5.0 run was made right before the
v0.5.1 one, on the same host:
[`results/r640-v0.5.0-rerun.json`](results/r640-v0.5.0-rerun.json).

| scenario | v0.5.0 | v0.5.1 | | µs server CPU/req | in-process ns/op |
|---|---|---|---|---|---|
| `many` | 84,892 | 90,817 | **+7.0%** | 16.8 → 15.7 | 2,469 → 1,899 |
| `static` | 93,491 | 99,175 | **+6.1%** | 14.7 → 13.9 | 1,490 → 969 |
| `json` | 86,291 | 91,404 | **+5.9%** | 16.3 → 15.6 | 2,461 → 1,841 |
| `params3` | 86,003 | 88,663 | +3.1% | 16.8 → 16.2 | 2,715 → 2,165 |
| `post` | 80,959 | 82,978 | +2.5% | 18.3 → 17.6 | 3,726 → 3,137 |
| `param` | 88,555 | 88,729 | +0.2% | 16.2 → 15.7 | 2,255 → 1,710 |

Every scenario saves 520–620 ns in process and 3–7% of server CPU per request,
with allocations unchanged. The five other frameworks moved by a median of 0.8%
and at most 2.4% between the two runs, so the throughput gains above 2.4% are
real; `param` gained in CPU time but not in throughput.

```bash
go run ./cmd/compare -base results/r640-v0.5.0-rerun.json -new results/r640-v0.5.1.json
```

### What v0.5.0 changed

A v0.2.0 run was made on the same host the same afternoon, right before the
v0.5.0 one: [`results/r640-v0.2.0.json`](results/r640-v0.2.0.json).

| scenario | v0.2.0 | v0.5.0 | | µs server CPU/req | allocs/op |
|---|---|---|---|---|---|
| `json` | 80,546 | 88,871 | **+10.3%** | 17.6 → 16.2 | 3 → 3 |
| `many` | 82,165 | 88,558 | **+7.8%** | 17.5 → 16.3 | 5 → 5 |
| `param` | 82,373 | 88,583 | **+7.5%** | 17.3 → 16.1 | 5 → 5 |
| `static` | 89,445 | 94,996 | **+6.2%** | 15.5 → 14.4 | 2 → 2 |
| `post` | 76,206 | 80,724 | **+5.9%** | 19.6 → 18.3 | 5 → **6** |
| `params3` | 82,174 | 86,320 | **+5.0%** | 17.8 → 16.8 | 5 → 5 |

goichi gained 5.0–10.3% on every scenario and spent 6–8% less server CPU per
request, well clear of the noise measured below, so the gain is real.

```bash
go run ./cmd/compare -base results/r640-v0.2.0.json -new results/r640-v0.5.0.json
```

It cannot be pinned on one change. v0.2.0 to v0.5.0 updates goichi's own
dependencies, among them `fasthttp` v1.73.0 to v1.80.0 and `goccy/go-json`
v0.10.6 to v0.12.0. goichi serves on `fasthttp`, and the update is forced on
fiber and atreugo too, because a module graph carries one version of it; the
load generator uses it as well. Neither of those two frameworks moved, which
suggests `fasthttp` is not where goichi's gain comes from, but this benchmark
does not separate the causes.

`post` now makes one more allocation per request (5 → 6) while allocating 19%
fewer bytes (213 → 173 B). `cmd/compare` reports that as a regression, as it
should: allocation counts are deterministic. It is not visible in throughput or
CPU time, which both improved.

The extra allocation comes from `goccy/go-json` v0.12.0, not from goichi, whose
request path did not change between the two releases. Decoding this body alone
takes 2 allocations and 128 B with v0.10.6 and 3 allocations and 88 B with
v0.12.0 — the whole difference the benchmark sees. Older versions copied the
input once and let every decoded string point into that copy; v0.12.0 reuses
its input buffer and copies each string out on its own, as `encoding/json`
does, so a decoded string no longer keeps the whole body alive. The request
body here has two string fields, hence one allocation more. go-json can skip
the copy with `DecodeNoCopyString`, but goichi decodes straight from fasthttp's
request buffer, which is reused after the request, so a string kept by a
handler would be overwritten. The copy is the correct trade.

### How much of this is noise

The v0.2.0 and v0.5.0 runs measured all six frameworks, so the five whose code
did not change between them are a control group for the host itself:

| `static`, unchanged frameworks | v0.2.0 run | v0.5.0 run | drift |
|---|---|---|---|
| atreugo | 104,774 | 105,525 | +0.7% |
| fiber | 105,613 | 104,890 | −0.7% |
| gin | 69,097 | 69,275 | +0.3% |
| echo | 68,720 | 69,111 | +0.6% |
| chi | 66,210 | 66,921 | +1.1% |

Across all six scenarios those five frameworks drift by at most 4.9% between the
two runs, a median of 0.8%, and the spread inside the v0.5.0 run is
±0.2–5.8% (median ±1.2%). Differences smaller than that are not differences —
which is why goichi's 0.8% and 1.3% over fiber on `param` and `params3` are
reported as ties and its 14.0% on `many` is not.

The host is not otherwise idle: it also runs a Kubernetes test environment. The
runs were started only after it had been at least 97% idle for several minutes,
and it was checked every two minutes for competing load. The pinned cores keep
the benchmark off the rest of the machine, not the rest of the machine off them,
so the drift figures above include that background. It is a reason to reproduce
these numbers rather than trust them.

### In-process figures

The in-process phase measures allocations, and there goichi's `post` path is the
lightest in the comparison — 5 allocations per request against fiber's 9 and
gin's 14. Its nanoseconds-per-operation figures, however, are among the slowest here
(817 ns on `static` against fiber's 365 ns; only chi is slower), which is not consistent with its
HTTP result and should not be read as a cross-framework ranking: the phase calls
each framework's own handler through each framework's own request object, and
those are not the same object. Its job is to compare a framework against its own
past, which is what the version tables above use it for.

Charts and the HTML report are generated into `docs/` by `cmd/report`, and the
raw measurements land in `results/`, one JSON file per run.

### Earlier results: Xeon E3-1230 v6, 2026-08-13

The first published runs were made on a different machine — Xeon E3-1230 v6 (4
cores, hyper-threading off, governor pinned to `performance`), Ubuntu 24.04,
Go 1.26.4 — so their figures are not comparable with the tables above. On that
host goichi v0.2.0 also came third of six. Raw runs:
[`results/linux-v0.1.0.json`](results/linux-v0.1.0.json) and
[`results/linux-v0.2.0.json`](results/linux-v0.2.0.json).

goichi v0.2.0 stopped copying the parameter map on every candidate branch while
matching. v0.1.0 against v0.2.0 on that host:

| scenario | v0.1.0 | v0.2.0 | | allocs/op |
|---|---|---|---|---|
| `params3` | 84,322 | 101,800 | **+20.7%** | 16 → 5 |
| `many` | 87,485 | 103,938 | **+18.8%** | 22 → 5 |
| `post` | 86,594 | 95,093 | +9.8% | 7 → 5 |
| `json` | 95,669 | 103,947 | +8.7% | 7 → 3 |
| `param` | 97,370 | 103,018 | +5.8% | 8 → 5 |
| `static` | 111,896 | 114,098 | +2.0% | 4 → 2 |

The gain lands where the change predicts it should: the routes that capture the
most parameters gain the most, and `static` — which never touched the parameter
map — barely moves. The five unchanged frameworks drifted by at most 2.9%
between those two runs (median 0.8%).

```bash
go run ./cmd/compare -base results/linux-v0.1.0.json -new results/linux-v0.2.0.json
```

## Running it

```bash
go run ./cmd/goichi-bench -out results/latest.json   # measure (~11 min), needs Go 1.27
go run ./cmd/report -in results/latest.json -out docs # render charts + report
```

The default run measures atreugo, fiber, goichi, gin and Laravel for Go.
Laravel for Go needs Go 1.27, and every Go framework in a run is built with the
`go` that runs it, so the default run needs Go 1.27 too (see
[How the comparison is kept honest](#how-the-comparison-is-kept-honest)). With
an older Go, leave `laravel` out with `-frameworks`.

Useful flags:

| flag | default | meaning |
|---|---|---|
| `-frameworks` | the five above | comma-separated subset, e.g. `goichi,fiber`; also takes `echo`, `chi`, `goichi-rs`, `axum`, `actix`, `laravel-rs`, `laravel-rs-bare`, `laravel-bare` and the `gx-*` variants, which run only when named |
| `-phase` | `all` | `http` or `micro` to run one phase |
| `-connections` | `64` | concurrent connections in the HTTP phase |
| `-duration` | `5s` | measured window per scenario |
| `-repeat` | `3` | measurements per scenario; the median is kept |
| `-benchtime` | `1s` | measured window per in-process benchmark |

The run exits non-zero if any framework fails the correctness gate.

### The Rust frameworks

`goichi-rs`, `axum`, `actix` and Laravel for Rust are served by one Cargo binary in
`rust/`, which the orchestrator builds with `cargo build --release --locked`
whenever one of them is selected — so a run that includes them needs a Rust
toolchain (1.99 or newer, which Laravel for Rust requires) on the PATH. Being
one binary, all of them are built by the same Rust, as every Go framework in a
run is built by the same Go. They are not in the default run; name them, e.g.
`-frameworks goichi-rs,axum,laravel-rs`.

They go through the same correctness gate and the same load generator as the
Go frameworks, and get as many tokio worker threads as a Go server gets
`GOMAXPROCS`. They have no in-process figures: those time a Go handler inside
the Go runtime, so the Rust frameworks are reported `n/a` there. goichi-rs is
pinned to its crates.io release in `rust/Cargo.toml`; goichi-rs installs
security headers on every response by default, as goichi does, while axum and
actix install no middleware. Every tokio runtime is built with `enable_all()`;
actix runs on its own per-worker runtime, with as many workers as the server
has threads.

[Laravel for Rust](https://github.com/laravel/rust-framework) (crate
`laravel-rust`, pinned in `rust/Cargo.toml`) is built on axum and tokio, and
shares the binary's axum, hyper and tokio with the `axum` control. Like Laravel
for Go it is measured two ways:

| name | routes | middleware |
|---|---|---|
| `laravel-rs` | API routes at the root (`api_prefix("/")`) | Laravel's defaults |
| `laravel-rs-bare` | routes without a group | global middleware removed |

Both serve through Laravel's own `Application::serve`, on a tokio runtime with
`-threads` worker threads, with `APP_URL` set to the address served. Logging
is switched off: Laravel for Rust writes a line per request to stderr by
default, and no other framework here logs requests.

The Rust build needs a C compiler and linker: Laravel for Rust pulls in `ring`,
which compiles C. On a host without one (and without root), a
[zig](https://ziglang.org) tarball works: put a `cc` script first on the PATH
that runs `zig cc` with the same arguments, except that it rewrites
`--target=x86_64-unknown-linux-gnu`, which the `cc` crate passes, to
`--target=x86_64-linux-gnu`, the only form zig accepts:

```sh
#!/bin/sh
for a do
  shift
  case "$a" in
    --target=*-unknown-*) a=$(printf "%s" "$a" | sed "s/-unknown-/-/") ;;
  esac
  set -- "$@" "$a"
done
exec /path/to/zig cc "$@"
```

The binary still links against the host's glibc.

### Laravel for Go

[Laravel for Go](https://github.com/laravel/go-framework) (`go.laravel.com`) is
served by its own module in `laravel/`, pinned in `laravel/go.mod`, which it got
when this module still built on Go 1.26. The orchestrator builds
it with the same `go` as everything else in the run and drives it like the Rust
frameworks: same correctness gate, same load generator, `-threads` as its
`GOMAXPROCS`, no in-process figures.

It is measured two ways:

| name | routes | middleware | in the default run |
|---|---|---|---|
| `laravel` | API routes at the root (`APIPrefix: "/"`) | Laravel's defaults: security headers, trusted hosts, CORS, maintenance mode, method spoofing, string trimming | yes |
| `laravel-bare` | bare routes | none | no |

Both serve through Laravel's own `App.Serve` on `net/http`. The web route group
is not used: it adds sessions and CSRF checks, which a JSON API does not run.
`APP_URL` is set to the address served, as a deployed application sets it;
without it, Laravel's trusted-hosts check answers every request in production
with a 400.

## The regression gate

Record a baseline, change goichi, measure again, and let the exit code decide:

```bash
go run ./cmd/goichi-bench -out results/baseline.json
# ... change goichi ...
go run ./cmd/goichi-bench -out results/latest.json
go run ./cmd/compare -base results/baseline.json -new results/latest.json
```

Allocation and byte counts are deterministic, so they are allowed to move **0%**
— one extra allocation per request is a regression and is reported as one.
Timings are noisy, so they get a tolerance (`-tolerance`, default 15%; tail
latency gets double). `compare` exits non-zero when anything regresses.

## Benchmarking unreleased goichi

`go.mod` pins the published goichi release, so a fresh clone reproduces the
published numbers. To measure a working tree instead:

```bash
go mod edit -replace github.com/goichi-dev/goichi=../goichi
go run ./cmd/goichi-bench -frameworks goichi -out results/goichi-dev.json
go mod edit -dropreplace github.com/goichi-dev/goichi
```

## goichi-orm against GORM, bun, ent, sqlx and pgx

[`orm/`](orm) is a separate module that measures
[goichi-orm](https://github.com/goichi-dev/goichi-orm) next to plain
`database/sql`, sqlx, GORM, [bun](https://github.com/uptrace/bun) (the Go ORM,
not the JavaScript runtime), [ent](https://entgo.io) and, on Postgres, native
pgx: one row by id, a page of 100, `IN` with 10 ids, one insert, an insert of 100 rows and an update.

```bash
cd orm
go test -run '^$' -bench Overhead .   # the library alone, on a fake driver
export GOICHI_BENCH_POSTGRES="postgres://user:pass@localhost:5432/scratch?sslmode=disable"
export GOICHI_BENCH_MYSQL="user:pass@tcp(localhost:3306)/scratch?parseTime=true&loc=UTC"
export GOICHI_BENCH_MARIADB="user:pass@tcp(localhost:3307)/scratch?parseTime=true&loc=UTC"
go test .                             # every library reads and writes the same rows
go test -run '^$' -bench Database .   # on SQLite and the databases that are set
```

Use scratch databases: the table `patients` in them is dropped. SQLite needs none; its
file is a temporary one (`TMPDIR`).

- The libraries share one `*sql.DB` and one driver (pgx's `stdlib`,
  go-sql-driver/mysql). `pgx` uses its own pool, and bun on Postgres its own
  connection with the simple protocol, as
  [its documentation](https://bun.uptrace.dev/postgres) shows: bun writes the
  values into the SQL text itself instead of sending them apart. On MySQL and
  MariaDB that saves it the prepare round trip the others make.
- GORM runs with `SkipDefaultTransaction` and no logger, its fast settings.
  It reads the keys of a 100-row insert back on Postgres and MariaDB, and so
  do bun and ent where the database can return them; the others do not.
- `goichi-orm-cached` is goichi-orm with `CacheStatements(64)` on MySQL and MariaDB, and
  `gorm-prepared` GORM with `PrepareStmt`: both keep statements prepared and save the
  prepare round trip. pgx does so by itself on Postgres.
- On SQLite every library shares `modernc.org/sqlite`, with WAL and `synchronous=NORMAL`
  (GORM through `libtnb/sqlite`, which uses the same driver). The table is not `STRICT`,
  as the others read a time only from a `DATETIME` column.
- ent works on its own generated type, so its rows are copied into the shared
  struct. Its client in `orm/ent` is generated by ent v0.14.6.
- `Overhead` answers from memory, so it shows what a library adds per call,
  not what a request costs: with a real database the round trip dominates.
- `GOICHI_BENCH_ROTATE=n` starts with another library, to spread ordering
  effects over several runs.

### Results: goichi-orm v0.1.0 on the R640

Two nights on the R640 (2026-12-17 and 2026-12-18), 12 rounds each, every
round starting with another library (`GOICHI_BENCH_ROTATE`), 2 s per
benchmark. The benchmark ran on 4 pinned threads (`taskset -c 33,35,37,39`,
`GOMAXPROCS=4`), the databases in Docker on 4 others (`--cpuset-cpus
41,43,45,47`, data on tmpfs): Postgres 17, MySQL 8.4, MariaDB 11.4. Built by
Go 1.27.5 with goichi-orm 6978c33 (the code of v0.1.0), sqlx 1.4.0, GORM 1.31.2, bun 1.3.0, ent
0.14.6, pgx 5.13.0 and go-sql-driver/mysql 1.11.0. Each round first checked
that every library reads and writes the same rows, on all three databases.

The two nights agree: benchstat finds the geometric mean of the times 0.06%
apart, and only 4 of 150 benchmarks differ significantly, none by more than
1.9%. The tables give the median of all 24 rounds, its ratio to plain
`database/sql`, and the allocations per call. Raw rounds, the load samples
taken every 5 s during each round, and the comparison of the nights are in
[`results/orm-r640-6978c33`](results/orm-r640-6978c33).

**Postgres**

| | database/sql | goichi-orm | sqlx | GORM | bun | ent | pgx |
|---|---:|---:|---:|---:|---:|---:|---:|
| ByID | 90 µs ×1.00, 30 | 95 µs ×1.05, 38 | 94 µs ×1.04, 35 | 111 µs ×1.23, 78 | 158 µs ×1.74, 43 | 109 µs ×1.20, 106 | 90 µs ×1.00, 15 |
| Page100 | 541 µs ×1.00, 765 | 570 µs ×1.05, 672 | 605 µs ×1.12, 870 | 821 µs ×1.52, 1441 | 713 µs ×1.32, 781 | 570 µs ×1.05, 1450 | 514 µs ×0.95, 651 |
| In10 | 135 µs ×1.00, 104 | 142 µs ×1.05, 115 | 146 µs ×1.09, 132 | 177 µs ×1.31, 226 | 274 µs ×2.04, 120 | 161 µs ×1.19, 266 | 130 µs ×0.97, 79 |
| Insert | 92 µs ×1.00, 21 | 94 µs ×1.03, 24 | 97 µs ×1.05, 33 | 110 µs ×1.20, 63 | 166 µs ×1.81, 28 | 101 µs ×1.10, 75 | 90 µs ×0.98, 13 |
| Insert100 | 1429 µs ×1.00, 937 | 1505 µs ×1.05, 632 | 1506 µs ×1.05, 452 | 1765 µs ×1.24, 1376 | 4527 µs ×3.17, 828 | 1933 µs ×1.35, 3986 | 1414 µs ×0.99, 934 |
| Update | 115 µs ×1.00, 9 | 118 µs ×1.03, 17 | 119 µs ×1.04, 19 | 132 µs ×1.15, 56 | 168 µs ×1.47, 12 | 125 µs ×1.09, 64 | 115 µs ×1.00, 7 |

**MySQL**

| | database/sql | goichi-orm | sqlx | GORM | bun | ent |
|---|---:|---:|---:|---:|---:|---:|
| ByID | 140 µs ×1.00, 28 | 144 µs ×1.02, 36 | 142 µs ×1.01, 33 | 164 µs ×1.17, 79 | 99 µs ×0.71, 34 | 166 µs ×1.19, 106 |
| Page100 | 651 µs ×1.00, 466 | 680 µs ×1.04, 373 | 718 µs ×1.10, 571 | 975 µs ×1.50, 1442 | 747 µs ×1.15, 772 | 776 µs ×1.19, 1450 |
| In10 | 233 µs ×1.00, 77 | 245 µs ×1.05, 88 | 245 µs ×1.05, 102 | 278 µs ×1.19, 229 | 190 µs ×0.82, 111 | 268 µs ×1.15, 258 |
| Insert | 198 µs ×1.00, 19 | 208 µs ×1.05, 22 | 209 µs ×1.05, 31 | 220 µs ×1.11, 56 | 151 µs ×0.76, 20 | 212 µs ×1.07, 66 |
| Insert100 | 2525 µs ×1.00, 619 | 2618 µs ×1.04, 616 | 2584 µs ×1.02, 433 | 2666 µs ×1.06, 1045 | 2123 µs ×0.84, 717 | 2835 µs ×1.12, 2960 |
| Update | 134 µs ×1.00, 17 | 142 µs ×1.05, 25 | 141 µs ×1.05, 27 | 153 µs ×1.14, 64 | 88 µs ×0.66, 17 | 150 µs ×1.11, 69 |

**MariaDB**

| | database/sql | goichi-orm | sqlx | GORM | bun | ent |
|---|---:|---:|---:|---:|---:|---:|
| ByID | 152 µs ×1.00, 28 | 163 µs ×1.07, 36 | 157 µs ×1.03, 33 | 178 µs ×1.17, 79 | 108 µs ×0.71, 34 | 181 µs ×1.18, 106 |
| Page100 | 642 µs ×1.00, 466 | 675 µs ×1.05, 373 | 709 µs ×1.10, 571 | 961 µs ×1.50, 1442 | 741 µs ×1.15, 772 | 766 µs ×1.19, 1450 |
| In10 | 252 µs ×1.00, 77 | 264 µs ×1.04, 88 | 267 µs ×1.06, 102 | 296 µs ×1.17, 229 | 205 µs ×0.81, 111 | 288 µs ×1.14, 258 |
| Insert | 143 µs ×1.00, 19 | 151 µs ×1.06, 22 | 150 µs ×1.05, 31 | 173 µs ×1.21, 71 | 106 µs ×0.74, 28 | 152 µs ×1.06, 66 |
| Insert100 | 1848 µs ×1.00, 619 | 1967 µs ×1.06, 616 | 1912 µs ×1.03, 433 | 2094 µs ×1.13, 1061 | 1959 µs ×1.06, 826 | 2140 µs ×1.16, 2960 |
| Update | 144 µs ×1.00, 17 | 149 µs ×1.04, 25 | 151 µs ×1.05, 27 | 166 µs ×1.15, 64 | 95 µs ×0.66, 17 | 159 µs ×1.10, 69 |

**Overhead**

| | database/sql | goichi-orm | sqlx | GORM | bun | ent |
|---|---:|---:|---:|---:|---:|---:|
| ByID | 2.0 µs ×1.00, 9 | 4.4 µs ×2.24, 17 | 3.8 µs ×1.95, 14 | 15 µs ×7.48, 57 | 6.8 µs ×3.46, 15 | 13 µs ×6.68, 85 |
| Page100 | 71 µs ×1.00, 216 | 97 µs ×1.36, 123 | 130 µs ×1.82, 321 | 318 µs ×4.45, 858 | 153 µs ×2.14, 225 | 141 µs ×1.98, 901 |
| In10 | 11 µs ×1.00, 35 | 17 µs ×1.55, 46 | 20 µs ×1.83, 63 | 45 µs ×4.18, 153 | 24 µs ×2.21, 44 | 30 µs ×2.82, 197 |
| Insert | 2.4 µs ×1.00, 13 | 3.8 µs ×1.59, 16 | 5.7 µs ×2.38, 25 | 14 µs ×6.06, 55 | 7.1 µs ×2.98, 18 | 8.8 µs ×3.68, 66 |
| Insert100 | 95 µs ×1.00, 812 | 122 µs ×1.29, 507 | 156 µs ×1.65, 327 | 285 µs ×3.02, 1148 | 237 µs ×2.51, 717 | 458 µs ×4.85, 3658 |
| Update | 1.2 µs ×1.00, 6 | 2.7 µs ×2.27, 14 | 3.5 µs ×2.95, 16 | 12 µs ×10.64, 53 | 4.7 µs ×4.00, 11 | 8.0 µs ×6.80, 61 |

On a real database the round trip dominates. Above `database/sql`, goichi-orm
takes 2 to 7 percent, sqlx 1 to 12, ent 5 to 35 and GORM 6 to 52; pgx on its own
pool is up to 5% faster. bun is the fastest on most operations on MySQL and
MariaDB because it skips the prepare round trip (see above), and the slowest on
Postgres, over its own connection with the simple protocol. `Overhead` shows the
libraries alone: goichi-orm adds the least of them on every operation but one
row by id, where sqlx is a little faster.

### Results: goichi-orm 34f3ce7 (after v0.2.0) on the R640

One night (2026-12-22), the same setup and 12 rounds, goichi-orm 34f3ce7 (v0.2.0
and its two fixes, the v0.2.1 candidate): rounds and the benchstat comparison
with the v0.1.0 nights are in
[`results/orm-r640-34f3ce7`](results/orm-r640-34f3ce7). goichi-orm allocates
exactly as v0.1.0 did on all 150 benchmarks. Against a real database every
library took up to 56 percent longer than in the v0.1.0 nights, plain
`database/sql` as much as the others (MySQL `Update` +56%, Postgres `Page100`
+2%, Postgres `Insert100` 4% shorter), so that change is the databases' and
not the libraries'. goichi-orm's
ratio to `database/sql` stayed within ±0.02 of the tables above, or dropped,
on every database operation. In `Overhead` it takes 0.5 to 2.7 percent longer
(`ByID` +2.7%, `Insert100` +2.5%), while `database/sql` moved by 0.9% or less.

## How the comparison is kept honest

**Every framework returns the same bytes.** Before any timing, each server is
asked every scenario once and its response is compared against a fixed expected
body. A framework that answers something shorter, or with a different status,
fails the gate and the run fails with it — being fast by doing less is not
available.

**Each framework is used the way its own documentation shows.** Its own router
syntax, its own JSON writer, its own request binder, and whatever middleware it
installs by default. Where a framework does more work per request because that
is what it ships, the cost is counted: that is what its users actually pay.

**Every Go framework in a run is built by the same Go.** A new Go release does
not speed every framework up by the same amount. Go 1.27, for example, makes
small allocations up to 30% cheaper and moves the standard `encoding/json` onto
its v2 implementation: a framework that allocates often, or decodes JSON with
the standard library, gains more from it than one that does neither. Measuring
one framework on 1.27 next to another on 1.26 would credit the framework with
the toolchain's work. The orchestrator therefore builds the worker and the
`laravel/` module with `GOTOOLCHAIN=local`: the `go` that runs it builds
everything, and a module that needs a newer Go fails to build instead of
quietly fetching another toolchain. The Go version is recorded in the result
file. Results from different Go versions are not compared with each other as if
only the frameworks had changed.

**One framework per process, one at a time.** No two frameworks share a heap, a
garbage collector or a scheduler. The load generator is pinned to half the
machine's cores and the server to the other half, so neither starves the other.

**The median of repeated measurements**, with the spread between fastest and
slowest repeat recorded next to it. A difference smaller than that spread is
not a difference.

**Server CPU time per request is measured, not inferred.** The orchestrator
reads the server process's own CPU counters around the measured window
(`GetProcessTimes` on Windows, `/proc/<pid>/stat` on Linux). This matters
because a loopback interface saturates before a modern Go router does: once
every framework is bounded by the same network path they report almost the same
throughput, while CPU per request keeps separating them.

**Latency is measured with a clock that can see it.** On Windows `time.Now()`
advances in steps of about half a millisecond — longer than the request being
timed — so percentiles taken from it collapse into "0 ms" and "1 ms". The load
generator uses `QueryPerformanceCounter` there instead.

**The system timer period is pinned for the length of the run.** Windows wakes a
waiting thread on a timer whose period defaults to 15.625 ms, and the Go runtime
raises it to 1 ms only while it has timers to service, dropping it again when
the process goes briefly idle — so which period is in force during a measurement
is decided by unrelated activity on the machine. A measurement that straddles a
drop sees requests wait for the next tick: throughput falls by a factor of
three, tail latency lands exactly on 15.6 ms, and CPU time per request does not
move at all, because the work per request never changed and only the waiting
grew. Unpinned, one framework measured anywhere between 40k and 180k req/s
within a single run, a gap far wider than any real difference between the
frameworks. The orchestrator now holds the finest period from start to finish
and records it in the result file, so a run made without it can be recognised
later.

## What these numbers do not say

- **Throughput here is a floor, not a ceiling.** Client and server share one
  machine; on a saturated loopback the frameworks bunch together.
- **The in-process phase compares a framework with its own past first.** Across
  stacks it also compares two different request objects: a fasthttp
  `RequestCtx` is not a `net/http` `Request`, and that difference is inside the
  measurement.
- **atreugo has no in-process figures.** It keeps its `fasthttp.RequestHandler`
  unexported, so it can only be driven through a real listener. It takes part
  in the HTTP phase and is reported as `n/a` in the in-process one.
- **goichi does more per request than the others.** Its defaults install a
  panic recoverer and six security headers (`X-Content-Type-Options`,
  `X-Frame-Options`, `Referrer-Policy`, `X-Xss-Protection`,
  `Content-Security-Policy`, `Strict-Transport-Security`) on every response.
  fiber, gin (`gin.New`), echo, chi and atreugo are measured with no middleware
  at all, as they ship. Its figures include that work, as its users pay for
  it. Turning the headers off to close the gap would measure a configuration
  nobody runs by default.
- **One machine, one operating system.** Numbers measured elsewhere are not
  comparable to these. Re-run the suite on the host you care about.

## Layout

```
cmd/goichi-bench   orchestrator: runs every framework, writes the result JSON
cmd/report         result JSON -> SVG charts + HTML report
cmd/compare        two result JSONs -> regression verdict
cmd/worker         serves, or measures, exactly one framework (spawned)
internal/apps      one REST application per framework, identical routes
                   (+ echo, chi, goichi-rs, axum, actix, laravel-rs, laravel-bare and the gx-*
                   variants of goichi, run only when named)
rust/              the same routes on goichi-rs, axum and Laravel for Rust
                   (one Cargo binary)
laravel/           the same routes on Laravel for Go (its own Go 1.27 module)
orm/               goichi-orm against database/sql, sqlx, GORM, bun, ent and pgx (its own module)
internal/loadgen   HTTP load generator and latency histogram
internal/micro     in-process measurement
internal/procstat  another process's CPU time
internal/clock     a monotonic clock fine enough to time one request
internal/chart     SVG charts and the HTML report
```

## License

MIT — see [LICENSE](LICENSE).
