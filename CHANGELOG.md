# Changelog

## 0.1.0

The first stable release. Six downloads: `classload-windows-amd64.exe`, `classload-windows-arm64.exe`, `classload-linux-amd64`, `classload-linux-arm64`, `classload-darwin-amd64`, `classload-darwin-arm64`, with `SHA256SUMS.txt` covering all six. The earlier `v0.1.0-dev` pre-release carried only two of them and is superseded.

Everything below is in that build; only test, README and message wording fixes landed between the dev build and this one.

### Added
The first published build. Tag `v0.1.0-dev` is marked as a pre-release and carries `classload-windows-amd64.exe` and `classload-linux-amd64`, with `SHA256SUMS` next to them. Everything below is in that build; only test, README and message wording fixes have landed since. Version strings still say `dev`.

### Added
- Engine: closed, open and staged workloads (`stages`, `profile`), `iterations`, `per_vu`, `start_after`, scenario `weight`, `pacing`, `graceful_stop`, `env`, `warmup`, dropped-iteration reporting, `vu_pool`.
- Steps: HTTP (form, multipart, `body_file`), WebSocket, `extract` (json path, regex, header, cookie, `default`, `required`), checks, `group` transactions, custom metrics with `record`, `include`, `setup` and `teardown`, think-time kinds.
- Feeders (CSV, JSON; queue, circular, random).
- Latency reported twice: response (from the intended start) and service (send to last byte).
- Thresholds with `abort_on_fail`; a run where every request failed now fails.
- CLI: `run`, `plan`, `mock`, `serve`, `import` (HAR, curl, OpenAPI, Postman), `record`, `gate`, `runs`, `compare`, `check`, `worker`.
- `gate`: thresholds, baseline regression, JUnit, Prometheus text, GitHub annotations, webhook.
- Live dashboard (SSE) with start and stop through the API.
- Cluster workers with token and certificate.
- `classload check`: 47 security and resilience checks, L0, L1 and L2 (resilience, with typed confirmation); optional `--smart`/`--ai` assist that never lowers coverage, and a bounded `--agent` verification loop whose probes confirm or contradict findings.
- Safety: ownership confirmation, allowlist, blocklist, hard caps lifted only by flags, redaction of secrets.
- Local mock target with latency, jitter, error rate, auth, rate limit, WebSocket.
- Docs: README, quickstart, reference, cookbook, FAQ, with real output.

### Fixed
- HTTP/2 is now provable: the negotiated protocol is recorded per response, `run` prints a `protocols` line (always when `http2: true`, otherwise with `-v`), and a WARNING appears when `http2: true` was asked but responses came back over HTTP/1.x. The run summary carries the same warning.
- `gate -openmetrics`: the usage text no longer prints a stray `run` value name, and `run_info` takes version and target from the summary written by `run` (credentials, query and fragment are stripped from the target).
- Dashboard: a replayed finish on reload no longer re-saves the run (stop() takes a no-save flag).
- Dashboard: chart autoscale ignores the first two warmup samples, and the header wraps on narrow screens.
- Terminal output: error causes are stripped of control characters, kept to one line and capped at 300 characters.
- `mock`: `--listen` and `--grpc` refuse non-loopback addresses unless `--allow-non-loopback` is given.
- Dashboard compare selector escapes run ids.
- Dashboard: time axis, header and run name come from the running test (plan), not the form; the empty-state banner collapses without a layout jump; a Stop button stays reachable on narrow screens during a run.
- `--max-vus`, `--max-rate`, `--max-rps` and `--max-time` with zero or a negative value are usage errors.
- JSON test files with a wrong type report a line and a plain message, like YAML.
- `import --out` no longer suggests `--force` when the real problem is a missing directory.
- Prometheus text and OpenMetrics export use scenario and step as labels.
- `gate --openmetrics F` writes OpenMetrics text (the `passed` label is now a quoted string, as the format requires).
- `import` with a missing input file explains that the argument is a path or `-` for stdin.
- Dashboard: preset buttons update the header name, a Stop button no longer covers the profile tabs on narrow screens, a run started by the API or CLI is marked as such next to the form, the idle banner is gone (not just faded) once a run starts, and the top bar wraps cleanly at tablet widths.
- Cluster coordinator builds one merged snapshot per poll instead of two.

### Known gaps
- `init`, reports written by `run`.
- Parity ledger rows are not all updated.
- Prebuilt binaries only for linux-amd64 and windows-amd64. More targets (linux-arm64, darwin-amd64, darwin-arm64, windows-arm64) are for the next release; the pre-release was cut from an earlier tag and is not rebuilt.
