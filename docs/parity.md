# Parity with the top load-testing tools

Source: feature checklist rows 1-83 (see the matrix file the stream-7 critic sent). Status values: `not started`, `not planned` (out of scope by design), `built` (code merged, tests pass), `verified` (run for real; command and evidence recorded). A row may be called "matches/beats X" in a README only when it is `verified`.

| # | Section | Feature | Pri | Owner | Status | Evidence (command + result or screenshot) |
|---|---|---|---|---|---|---|
| 1 | A | Closed model: constant VUs for a duration | P0 | engine | verified | `classload run examples/local.yaml` vs local mock, 20 VUs 5s: 117,779 requests, 0 failed, p95 1.5ms (reviewer reruns agree). |
| 2 | A | Ramping VUs / stages (ramp up, hold, ramp down) | P0 | engine | built | Closed stages 4s to 30 VUs then 4s to 0 finished in 8.006s wall time (`time classload run`). Per-second VU curve not yet compared to the plan; partial. |
| 3 | A | Open model: constant arrival rate (req or iterations per sec) | P0 | engine | verified | Open 50/s for 5s vs local mock: 250 requests, 0 dropped. Overloaded (300/s, pool 5, 50ms latency): 1030 of 1500 arrivals dropped and reported with a WARNING. |
| 4 | A | Ramping arrival rate | P0 | engine | built | `profile` presets compile into stages for `rate` (open) tests: docs/scenarios.md Profiles; template docs/templates.md spike. No timed run recorded yet. |
| 5 | A | Shared iterations / per-VU iterations (fixed total work) | P0 | engine | built | Iterations and per_vu implemented in engine/run.go; no end-to-end measurement recorded yet. |
| 6 | A | Spike, soak, stress, breakpoint profiles as one-line presets | P0 | engine | built | `profile: soak | spike | stress | breakpoint`: docs/scenarios.md Profiles, docs/templates.md. No timed run recorded for each preset. |
| 7 | A | Breakpoint mode: auto-increase load until a threshold fails, report the knee | P0 | engine | built | `profile: breakpoint`, examples/stress-breakpoint.yaml (2 minute example, not run for the docs yet), docs/templates.md breakpoint. |
| 8 | A | Several scenarios in parallel with their own executor, start offset, env | P0 | engine | verified | `classload run` on examples/mixed-workload.yaml (duration shortened to 2s) vs local mock: passed, per-scenario series batch, login_burst, readers in the summary JSON. `start_after`, `env`, `weight` listed in CHANGELOG. |
| 9 | A | Think time: fixed, random range, distribution, pacing | P0 | engine | verified | `TestThinkAppliesToSingleStep`: 2 VUs, 100ms think, 2s gives about 40 requests (was thousands before the fix). Fixed, random and distribution kinds exist; pacing is in the spec but not run yet. |
| 10 | A | Max VU cap + "dropped iterations" metric when the open model cannot keep rate | P0 | engine | verified | Dropped arrivals counted per run (see row 3) and `TestMaxRPSCapEnforcedAtRuntime` shows the rps cap holds at runtime. |
| 11 | A | Graceful ramp-down, stop signal, abort on threshold | P0 | engine | built | `graceful_stop` and threshold `abort_on_fail` (CHANGELOG Added); abort tested in internal/engine and internal/ci/abort. |
| 12 | A | Weighted scenario mix (e.g. 70% browse, 30% buy) | P0 | engine | built | Scenario `weight`: CHANGELOG Added, examples/weights-pacing.yaml. |
| 13 | B | HTTP/1.1 with keep-alive, connection pool control, per-VU connections | P0 | httpx | built | internal/httpx (keep-alive pool); no connection-count measurement recorded yet. |
| 14 | B | HTTP/2 | P0 | httpx | built | HTTP/2 via the mock TLS server (`classload mock --tls`, docs/mock.md HTTPS, HTTP/2 and mTLS); `--http1-only` forces h1. |
| 15 | B | HTTPS/TLS: version, ciphers, SNI, insecure-skip-verify, client certs (mTLS) | P0 | httpx | built | `target.tls` cert_file/key_file/ca_file, mock mTLS (`--mtls require|optional`, docs/reference.md mock flags). |
| 16 | B | WebSocket (connect, send, receive, assert, long-lived) | P0 | wsx | built | WebSocket step (CHANGELOG Added), examples/websocket-ticker.yaml, mock `/ws`. |
| 17 | B | Server-sent events | P1 | proto (later) | not started | |
| 18 | B | gRPC | P1 | proto (later) | built | gRPC step, examples/grpc-echo.yaml, mock `--grpc` echo service with reflection (docs/mock.md). |
| 19 | B | HTTP/3 (QUIC) | P2 | proto (later) | not started | |
| 20 | B | Custom headers, query, JSON/form/multipart bodies, file upload | P0 | httpx | built | HTTP step form, multipart, `body_file` (CHANGELOG Added), examples/upload-multipart.yaml. |
| 21 | B | Redirect control, timeouts (connect, TTFB, total), retries | P0 | httpx | built | `target.request_timeout`, `keep_alive`, `max_conns_per_host` (docs/reference.md test file). Redirect control and retries not found. |
| 22 | B | Per-VU cookie jar and session state | P0 | httpx | built | One cookie jar per VU (`cookiejar.New` per VU in internal/engine/run.go, `Jar` in internal/httpx); mock `/login` sessions in examples/auth-cart.yaml. |
| 23 | B | Proxy support (HTTP CONNECT), custom DNS / host override, IPv4/IPv6 choice | P1 | httpx | not started | |
| 24 | B | Auth helpers: basic, bearer, API key, OAuth2 client-credentials with token refresh | P0 | httpx | built | `auth:` kinds bearer, basic, api_key, oauth2_client_credentials (internal/spec); examples/auth-helper.yaml, examples/auth-basic-apikey.yaml. |
| 25 | B | Compression (gzip/br), response body discard mode for max throughput | P0 | httpx | not started | |
| 26 | B | Browser/real-browser load (Playwright/TruClient) | X | proto (later) | not planned | Out of scope by design (priority X). |
| 27 | B | Database, SAP, Citrix, RDP, Oracle, mobile protocols | X | proto (later) | not planned | Out of scope by design (priority X). |
| 28 | C | Declarative scenario file (YAML) with variables and env substitution | P0 | scenario/engine | built | YAML test files with `${ENV}` substitution (internal/scenario); docs/scenarios.md. |
| 29 | C | Small scripting for logic (loops, conditionals, functions) | P0 | scenario/engine | not started | |
| 30 | C | Extract + correlate: regex, JSONPath, XPath, CSS selector, header, cookie | P0 | scenario/engine | built | `extract` from json path, regex, header, cookie with `default` and `required` (CHANGELOG). XPath and CSS selectors are not implemented. |
| 31 | C | Checks / assertions per request (status, body, header, latency, JSON value) that do not abort | P0 | scenario/engine | built | Checks that do not abort: examples/checks-all-kinds.yaml, docs/reference.md checks list. |
| 32 | C | Feeders / data files: CSV, JSON, sequential/random/circular/unique per VU | P0 | scenario/engine | built | CSV and JSON feeders, strategies queue, circular, random (CHANGELOG); examples/users.csv, examples/login/login-feeder.yaml. No per-VU unique mode. |
| 33 | C | Generated data helpers (random int/string/uuid/faker-style, timestamps) | P0 | scenario/engine | not started | |
| 34 | C | Groups / transactions: named multi-step timing | P0 | scenario/engine | built | `group` transactions: examples/setup-teardown-groups.yaml. |
| 35 | C | Setup and teardown hooks, shared data across VUs | P0 | scenario/engine | built | `setup` and `teardown`: examples/setup-teardown-groups.yaml. Shared data across VUs not separately tested. |
| 36 | C | Request/response tagging, custom metrics (counter, gauge, rate, trend) | P0 | scenario/engine | built | Custom metrics with `record` (CHANGELOG Added). |
| 37 | C | Importers: HAR, curl, OpenAPI, Postman | P0 | importer | built | `classload import har|curl|openapi|postman`: docs/importers.md, examples/import-demo.curl. OpenAPI and Postman not run for the docs. |
| 38 | C | Auto-correlation of dynamic values on import (tokens, CSRF, ids) | P1 | importer | built | `import har --correlate`: docs/importers.md Correlation. |
| 39 | C | Reuse a scenario in a unit-test-like "smoke" run (1 VU, 1 iteration) | P0 | scenario/engine | not started | |
| 40 | C | Modules / includes / reuse across files | P1 | scenario/engine | built | `include`: examples/include-shared-steps.yaml, examples/shared/. |
| 41 | D | HDR-histogram latency, p50/p90/p95/p99/p99.9/max | P0 | engine | built | internal/metrics tests pass; engine wiring pending |
| 42 | D | Coordinated-omission-correct timing in open model (latency measured from intended send time) | P0 | engine | built | internal/metrics tests pass; engine wiring pending |
| 43 | D | Phase breakdown per request: DNS, connect, TLS, send, wait (TTFB), receive | P0 | engine | not started | |
| 44 | D | Throughput: req/s, bytes in/out, error rate by class (timeout, reset, 4xx, 5xx, assertion) | P0 | engine | built | internal/metrics tests pass; engine wiring pending |
| 45 | D | Per-endpoint, per-group, per-tag breakdowns | P0 | engine | verified | Summary JSON from a real run carries http_req_duration, http_req_failed, http_reqs per scenario and per step (batch/echo, login_burst/login, readers/list); Prometheus text export shows them as labels. |
| 46 | D | Time-series at 1 s resolution for charts | P0 | engine | built | internal/metrics tests pass; engine wiring pending |
| 47 | D | Load-generator health: CPU, memory, GC, socket/FD usage; warn when generator is the bottleneck | P0 | engine | built | Dashboard strip: generator CPU, memory, open files, goroutines, saturation flag (screenshot from a real run); see also row 91. |
| 48 | D | Warm-up exclusion window | P1 | engine | built | `warmup` window (CHANGELOG Added). |
| 49 | D | Server-side metrics overlay (Prometheus scrape, /proc, custom endpoint) | P1 | dashboard/engine | not started | |
| 50 | E | Thresholds / SLOs on any metric with abort-on-fail and exit codes | P0 | report/engine | built | `thresholds` with `abort_on_fail`; `classload gate` exit codes (docs/reference.md Exit codes). |
| 51 | E | Thresholds scoped to tags/endpoints/percentiles/error-rate | P0 | report/engine | not started | |
| 52 | E | CI integration: stable exit codes, JUnit XML, GitHub Actions example, Docker | P0 | report/engine | built | examples/ci/ (GitHub Actions, GitLab, Jenkins), `gate --junit`, Dockerfile in the repo root. |
| 53 | E | Baseline comparison: run vs previous run / saved baseline with regression verdict | P0 | report/engine | built | `gate --baseline` and `--regression metric:stat:+10%` (docs/reference.md gate flags). |
| 54 | E | Notifications: webhook, Slack-style JSON, stdout summary | P1 | report/engine | built | `gate --webhook` (Slack-style JSON) and a stdout verdict. |
| 55 | F | Live web dashboard during the run (charts, VUs, rate, errors, percentiles) | P0 | dashboard | verified | `classload serve`, run started with POST /api/run on examples/local.yaml (14 s): live header, KPI cards, latency and throughput charts, thresholds panel; screenshots at 1400 and 390 px. |
| 56 | F | Start/stop/adjust load from the UI (change VUs or rate while running) | P1 | dashboard | built | Start and stop from the dashboard through POST /api/run and /api/stop (internal/dashboard/server.go). Changing VUs or rate while running is not implemented. |
| 57 | F | Self-contained HTML report (single file, offline, shareable) | P0 | report/engine | not started | |
| 58 | F | Export JSON, CSV, JUnit, Prometheus text, OpenMetrics | P0 | report/engine | built | JSON summary (`--summary-json`), JUnit (`gate --junit`), Prometheus text (`gate --prometheus`) and OpenMetrics (`gate --openmetrics`, tested). The CSV writer in internal/report is not reachable from the CLI. |
| 59 | F | Run history with search/filter and run-vs-run side-by-side compare | P0 | report/engine | built | `runs` and `compare` commands, dashboard compare tab (CHANGELOG Added). |
| 60 | F | Request/response sampling for failed requests (status, headers, truncated body) | P0 | report/engine | not started | |
| 61 | F | Auto-generated findings: "p99 doubled at 480 rps", saturation point, error-rate knee, generator-bound warning | P1 | report/engine | not started | |
| 62 | F | Print-friendly report / PDF via browser print CSS | P1 | report/engine | built | `@media print` rules in the dashboard (internal/dashboard/index.html). |
| 63 | F | Accessible, keyboard friendly UI, light/dark | P1 | dashboard | built | Light and dark themes and focus-visible styles in the dashboard; no screen-reader audit done. |
| 64 | G | Distributed run: coordinator + workers, results merged (histograms merged, not averaged) | P0 | cluster | built | Cluster code merged (coordinator, worker, --workers, --join); tests pass under -race per its author. Two reviewers ran it (reported by the lead, not re-measured here). Open: merged p50 (15ms) vs service p50 (0.1ms) in a closed run, and the summary's run window (20.0s for a 15s test). |
| 65 | G | Worker auto-join over one token/address, heartbeat, worker failure handling | P0 | cluster | built | Join registry and heartbeat tests pass. Degraded run prints RESULT: passed before exit 1; fix pending. A lost worker's last poll undercounts by up to about 1s (to be documented). |
| 66 | G | Per-worker breakdown and skew check (are workers equally loaded) | P1 | cluster | built | Per-worker results via OnWorkers callback; skew check not separately measured. |
| 67 | G | Single static binary, no JVM/Node/Python, cross-platform | P0 | cluster | built | Go build produces one binary (`go build ./cmd/classload`); `go vet` clean for linux and GOOS=windows. Other targets not built. |
| 68 | G | Container image and Kubernetes manifest example | P1 | cluster | built | Dockerfile in the repo root (ENTRYPOINT /classload). No Kubernetes manifest example yet, and no image build was run here. |
| 69 | G | Managed multi-region cloud load zones | X | cluster | not planned | Out of scope by design (priority X). |
| 70 | H | Non-local target requires explicit ownership confirmation (flag + typed host) | P0 | safety | built | internal/safety tests pass (go test ./internal/safety) |
| 71 | H | Target allowlist file; deny by default for anything not allowlisted | P0 | safety | built | internal/safety tests pass (go test ./internal/safety) |
| 72 | H | Hard caps (max VUs, max rate, max duration, max bandwidth) overridable only by an explicit flag | P0 | safety | built | internal/safety tests pass (go test ./internal/safety) |
| 73 | H | No default config pointing at any real site; examples only target the built-in local mock | P0 | safety | built | Examples target the local mock only; non-local targets need ownership confirmation (internal/safety, examples/refused.yaml). |
| 74 | H | Built-in local mock server (latency, errors, slow body, rate limits, WebSocket) to try the tool and to test classload itself | P0 | mock | verified | `classload mock` + `classload run examples/local.yaml` gave 117,779 requests, 0 failed; mock tests pass. `mock --tls --mtls require` starts. WebSocket mock route and --slow-chunk are not wired. |
| 75 | H | Blocklist: refuse duoforge.online and its subdomains in code, tests and docs | P0 | safety | built | internal/safety tests pass (go test ./internal/safety) |
| 76 | H | Redact secrets in logs and reports (headers, tokens, query keys) | P0 | safety | built | Redaction helpers in internal/safety (redact.go) and report wiring from the security round 2 patch; no end-to-end leak test recorded by me. |
| 77 | H | Dry-run: validate and print the plan (peak rate, estimated requests, bandwidth, target) before sending anything | P0 | safety | verified | `classload plan examples/local.yaml` prints target, caps, per-scenario peak, estimate and the safety decision; sends nothing. |
| 78 | I | Interactive guided mode: pick a goal (smoke, load, stress, spike, soak, breakpoint), fill target, get a ready plan | P0 | dashboard | not started | |
| 79 | I | Scenario builder in the UI (add requests, edit headers/body, import HAR) with a YAML preview | P1 | dashboard | not started | |
| 80 | I | Good errors with fix hints, `classload doctor` (checks ulimit, ports, clock, DNS, generator capacity) | P1 | cmd | not started | |
| 81 | I | Shell completion, man page, `--help` with examples | P1 | cmd | not started | |
| 82 | I | Plugin / extension API | P2 | cmd | not started | |
| 83 | I | Test-as-code docs, cookbook, 3 real example projects with screenshots | P0 | cmd | built | docs/cookbook.md, docs/quickstart.md, docs/templates.md with screenshots in docs/img/templates/. |
| 84 | B | gRPC (unary and streaming) | P1 | proto | built | Toys 3: internal/grpcx, dynamic calls through server reflection (v1 + v1alpha fallback), unary plus server/client/bidi streams, JSON messages, AllowHost and DialControlFor like httpx. The mock serves echotest.v1.Echo with reflection (`classload mock --grpc addr`), examples/grpc-echo.yaml passes against it, e2e covers the engine path, and a 27k-call flat-rate soak showed no connection churn or latency drift. |
| 85 | B | GraphQL (query/mutation over HTTP, variables, operation-name checks) | P1 | proto | built | Toys 3: internal/graphqlx over the httpx pool (same AllowHost/Control), JSON-typed variables, operation-name validation, errors array marks a status failure. |
| 86 | B | HTTP/3 (QUIC) via quic-go, experimental flag | P2 | proto | not started | Accepted for later; not before gRPC and GraphQL. |
| 87 | A | JavaScript scripting with goja (phase 2): sandboxed, no fs/process access, all network through the safety gate | P1 | scripting | not started | Accepted, after gRPC/GraphQL. Python scripting: rejected. |
| 88 | I | Natural-language to test (optional AI, free keys only; the tool works fully without it) | P2 | dashboard | not started | |
| 89 | F | Local rule-based bottleneck analysis (no key needed); optional AI explanation on top | P1 | report/metrics | not started | Owner: Useful 4. Covers row 61. |
| 90 | F | Prometheus remote-write and OpenTelemetry export, with a server-side telemetry overlay | P1 | metrics | built | `--prom-remote-write` and `--otel-endpoint` (internal/metrics/telemetry.go); not run against a real collector. |
| 91 | F | Load-generator self-monitoring (CPU, RAM, file descriptors of the generator) shown in the dashboard and flagged when saturated | P0 | metrics | verified | Dashboard strip from a real `classload serve` run: Generator CPU 3%, Memory 21 MB, Open files 20, Goroutines 50. |
| 92 | F | P99.9 percentile everywhere (summary, report, dashboard, thresholds) | P0 | metrics | built | HDR histograms record p999; `p999` is accepted as a threshold aggregate. Dashboard and report columns not checked. |
| 93 | F | Error classification (timeout, 5xx, refused, reset, TLS, DNS) in summary and report | P0 | metrics | built | Error kinds dial, timeout, reset, fd, network, check, dropped (internal/metrics, dashboard Responses panel). |
| 94 | F | Auto-correlation in the recorder (detect tokens and ids in responses and reuse them in later requests) | P1 | importer | built | Same importer correlation as row 38 (docs/importers.md Recorder, `classload record`). |
| 95 | F | Analytic store: run JSON files are enough; DuckDB/SQLite/Parquet not used | X | report | not planned | Out of scope by design (priority X). |
| 96 | A | Hot-path allocation reduction (sync.Pool, buffer reuse) with published benchmarks | P1 | engine | not started | Accepted. No comparison to other tools without a same-machine k6 run. We say GC-tuned, never "zero GC pauses". |
| 97 | A | fasthttp as the HTTP client | X | httpx | not planned | Out of scope by design (priority X). |
| 98 | F | Per-phase request timing (DNS, connect, TLS, TTFB) | P1 | httpx | not started | Known gap, roadmap. Only total response and service time are recorded today. Not built in this version. |
| 99 | B | Server-sent events (SSE) steps | P1 | proto | not started | Known gap, roadmap. Not built in this version. |
