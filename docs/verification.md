# Verification

## Gates

```console
$ test -z "$(gofmt -l .)"
$ go vet ./...
$ go test -race -count=1 ./...
ok  	github.com/Sifr-Dev/procstatd	1.012s
ok  	github.com/Sifr-Dev/procstatd/internal/api	1.015s
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	1.016s
$ go build ./...
```

CI (`.github/workflows/ci.yml`) runs gofmt, `go vet`, the race tests and the
build on Ubuntu for every push to `main` and every pull request.

## Coverage

```console
$ go test -race -count=1 -coverprofile=coverage.out ./...
ok  	github.com/Sifr-Dev/procstatd	1.014s	coverage: 8.6% of statements
ok  	github.com/Sifr-Dev/procstatd/internal/api	1.017s	coverage: 88.8% of statements
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	1.020s	coverage: 80.0% of statements
$ go tool cover -func=coverage.out | tail -1
total:									(statements)		74.4%
```

`main` is a thin wrapper around `run`, so its coverage is small by design; the
listen-address tests cover the part that decides where the server binds.

## The 23 tests

`internal/telemetry` (12 tests) drives the collector against fixture procfs
trees: advancing counters, identical counters, a partial counter reset, a
negative component delta, memory semantics, malformed CPU and memory input,
process disappearance and permission errors, and uptime parsing.

`internal/api` (9 tests) covers method restrictions, the 503 response for an
unavailable collector, the exact origin allowlist, rejection of unsafe origin
values, response headers, and the handler's JSON shape.

The root package (2 tests) checks that the default listen address is loopback on
port 8080 and can be overridden by `SYSMON_ADDR`. The loopback check binds the
same host on an ephemeral port, so it does not depend on 8080 being free.

## Live check

```console
$ go run .
{"time":"2026-12-01T07:40:43.877403342+02:00","level":"INFO","msg":"system telemetry daemon listening","address":"127.0.0.1:8080"}

$ curl -s localhost:8080/health
{"status":"ok"}

$ curl -s localhost:8080/api/sysmon
{"cpu":{"usage_percent":null,"status":"warming_up"},"memory":{"total_bytes":16564207616,"available_bytes":3308007424,"used_bytes":13256200192,"cache_bytes":3518943232},"processes":433,"system_uptime_seconds":100481,"collected_at":"2026-12-01T05:40:45.608749413Z"}

$ curl -s localhost:8080/api/sysmon
{"cpu":{"usage_percent":4.058338617628408,"status":"available"},"memory":{"total_bytes":16564207616,"available_bytes":3292856320,"used_bytes":13271351296,"cache_bytes":3518967808},"processes":429,"system_uptime_seconds":100482.01,"collected_at":"2026-12-01T05:40:46.617268632Z"}

$ curl -si -X POST localhost:8080/api/sysmon | head -3
HTTP/1.1 405 Method Not Allowed
Allow: GET
Cache-Control: no-store
```

The first sample is `warming_up` with a null percentage, the second one is a
real figure from the counter delta, and a POST is refused with `Allow: GET`.
