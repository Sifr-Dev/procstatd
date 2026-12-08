# Verification

**English** | [العربية](ar/verification.md)

## Gates

Run from the repository root on Linux 7.3.6 with Go 1.27.4:

```console
$ test -z "$(gofmt -l .)"
$ go build ./...
$ go vet ./...
$ go test -race -count=1 -coverprofile=coverage.out ./...
ok  	github.com/Sifr-Dev/procstatd	1.014s	coverage: 8.6% of statements
ok  	github.com/Sifr-Dev/procstatd/internal/api	1.016s	coverage: 88.8% of statements
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	1.031s	coverage: 80.0% of statements
$ go tool cover -func=coverage.out | tail -1
total:									(statements)		74.4%
```

`gofmt` lists no files, and `go build` and `go vet` produce no output. The
module has no third-party dependencies, so there is no download step.

CI (`.github/workflows/ci.yml`) runs the same checks on Ubuntu for every push to
`main` and every pull request: formatting, `go mod tidy` with a clean-tree
check, vet, race tests with a coverage profile, the coverage report and the
build.

## Test inventory

`go test -race -count=1 -v ./...` runs 24 test functions and 21 subtests, for 45
test runs:

| Package | Test functions | Subtests |
|---|---:|---:|
| `internal/telemetry` | 13 | 7 |
| `internal/api` | 9 | 14 |
| root (`main`) | 2 | 0 |

`internal/telemetry` has 12 fixture tests and one live procfs test. The fixture
tests build a temporary procfs tree and drive `Collect` through:

- an advancing sample, including the first-sample `warming_up` state, the CPU
  delta, memory arithmetic, the process count and uptime;
- identical counters across consecutive samples and recovery on the next
  advancing sample;
- a total counter that moves backwards, a single component that moves backwards
  while the total grows, and a partial reset that is followed by recovery;
- a negative user delta while the total and busy time both grow;
- malformed CPU counters and a missing `MemAvailable`;
- a missing procfs root;
- numeric and non-numeric process entries, process disappearance, permission
  errors and unexpected inspection errors.

`internal/api` drives the handler with a stub collector and covers:

- the snapshot JSON, `Content-Type`, `Cache-Control` and the default absence of
  `Access-Control-Allow-Origin`;
- the exact origin allowlist, `Vary: Origin`, blocked origins and preflight;
- preflight without an origin and preflight for a method other than `GET`;
- an unavailable collector producing `503`, a stable error code and no leak of
  the internal error text;
- `405` with `Allow: GET` on both routes;
- `/health`;
- origin parsing, including wildcards, credentials, paths, queries, fragments
  and empty entries;
- explicit JSON `null` for the three non-measuring CPU statuses.

The root package checks that the default listen address is loopback on port
8080, that `SYSMON_ADDR` overrides it, and that the default host can actually be
bound on an ephemeral port.

## Live procfs

`TestCollectLiveProc` reads the host `/proc` when the test process can see
`stat`, `meminfo` and `uptime`, and skips otherwise. It passes on the host used
for verification. It checks the current kernel's aggregate CPU line, the memory
fields and their byte conversion, a positive process count, a positive uptime, a
UTC timestamp, and a second sample whose status is `available` with a percentage
in range, `unchanged` with a null percentage, or `counter_reset` with a null
percentage.

The live test is an integration check, not a fixture. It runs on the Linux CI
runner. Benchmarks in `internal/telemetry/benchmark_test.go` also read the live
procfs and skip when it is unavailable; they are not part of the test run.

## Not tested against a real kernel

The following behaviours are covered only by fixtures, or not covered:

- CPU counter resets and CPU hotplug on a running host. The reset path is
  exercised with synthetic counters, not by rebooting or offlining a CPU.
- Permission failures on `/proc/stat`, `/proc/meminfo` or `/proc/uptime`, and
  `hidepid=1` or `hidepid=2` mounts.
- PID namespaces, mount namespaces, cgroup namespaces, lxcfs and container
  runtimes.
- Mid-file I/O errors, truncated procfs files, and a `meminfo` with an
  unsupported unit on a real kernel.
- Counter widths near the `uint64` limit and 32-bit kernel builds.
- Concurrent clients against a live collector. The collector mutex is in the
  design and the race detector runs the suite, but no test issues overlapping
  requests.
- HTTP read and write timeouts, shutdown draining and listener failure in a
  running process. The root tests cover address selection only.
- Malformed inputs beyond the cases listed above, and fuzzing of the parsers.
- Load, sustained request rates and memory growth over time.

## Coverage

`main` reports 8.6 percent because `main` and `run` are thin process wiring and
are not invoked by the tests. The listen-address decision they depend on is
tested directly. `internal/api` is at 88.8 percent and `internal/telemetry` at
80.0 percent. The remaining uncovered lines are the `run` and `main` wiring, the
logger option, parts of CORS preflight and response encoding, and parser branches
for overflow, an unsupported memory unit and a malformed uptime.
