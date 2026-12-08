# Benchmarks

**English** | [العربية](ar/benchmarks.md)

Two measurements: the cost of one collector scrape, and the round trip of one
HTTP request. Both run against the live `/proc` on one host, with the server and
client on the same machine.

- **Machine:** AMD Ryzen 7 7435HS (8 cores, 16 threads), 15 GiB RAM, Linux
  7.3.6-zen1-1-zen, Go 1.27.4, default `go build`.
- **Workload:** 671 visible process directories when the scrape benchmark
  started, 568 to 571 during the request benchmark, and a 262-byte JSON body.
- **Method:** a Go benchmark for the collector, then 200 sequential requests
  from Python `urllib` with one client and no concurrency.

The host is shared. Process count and load changed between runs, so the
measurements below include a second scrape run at a lower process count to show
the dependence.

## One scrape

The benchmark calls `Collect` repeatedly against `/proc`:

```console
$ go test -run '^$' -bench 'BenchmarkCollectRealProc|BenchmarkCountProcessesRealProc' -benchtime=2s -count=5 ./internal/telemetry
goos: linux
goarch: amd64
pkg: github.com/Sifr-Dev/procstatd/internal/telemetry
cpu: AMD Ryzen 7 7435HS
BenchmarkCollectRealProc-16           	    1569	   1456953 ns/op	  258649 B/op	    3614 allocs/op
BenchmarkCollectRealProc-16           	    1714	   1430338 ns/op	  258652 B/op	    3614 allocs/op
BenchmarkCollectRealProc-16           	    1635	   1442632 ns/op	  258687 B/op	    3614 allocs/op
BenchmarkCollectRealProc-16           	    1578	   1447476 ns/op	  258699 B/op	    3614 allocs/op
BenchmarkCollectRealProc-16           	    1660	   1453493 ns/op	  258790 B/op	    3616 allocs/op
BenchmarkCountProcessesRealProc-16    	    1704	   1347109 ns/op	  246334 B/op	    3530 allocs/op
BenchmarkCountProcessesRealProc-16    	    1770	   1388740 ns/op	  246587 B/op	    3534 allocs/op
BenchmarkCountProcessesRealProc-16    	    1720	   1389140 ns/op	  246992 B/op	    3540 allocs/op
BenchmarkCountProcessesRealProc-16    	    1768	   1389773 ns/op	  246480 B/op	    3533 allocs/op
BenchmarkCountProcessesRealProc-16    	    1726	   1362958 ns/op	  245946 B/op	    3525 allocs/op
PASS
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	25.249s
```

Medians over the five runs:

| Measurement | Time | Allocation |
|---|---:|---:|
| Full scrape, four procfs inputs | 1.447 ms | 259 KB, 3614 objects |
| Process-directory scan | 1.389 ms | 246 KB, 3533 objects |

The scan is 96 percent of the scrape. It reads the procfs root once and calls
`Info()` on each numeric entry, so its cost is linear in the number of visible
PIDs. The three file reads account for the remaining 0.058 ms.

An earlier run at 457 to 464 visible processes produced a 0.997 ms median for
the full scrape and 0.936 ms for the scan. The additional 210 process
directories in the run above added about 0.45 ms, or roughly 2.1 microseconds
per directory. That ratio is consistent with one directory read and one stat per
PID.

## One request

The request run issued 200 sequential `GET /api/sysmon` calls against port
18080 while 568 to 571 processes were visible:

```console
$ python3 - <<'PY'
import statistics, time, urllib.request
url = "http://127.0.0.1:18080/api/sysmon"
times = []
for _ in range(200):
    t0 = time.perf_counter()
    with urllib.request.urlopen(url) as r:
        body = r.read()
    times.append((time.perf_counter() - t0) * 1000)
times.sort()
print(f"n={len(times)} p50 {statistics.median(times):.3f} ms "
      f"p99 {times[int(0.99*len(times))]:.3f} ms max {times[-1]:.3f} ms")
print(f"mean {sum(times)/len(times):.3f} ms, last body {len(body)} bytes")
PY
n=200 p50 2.159 ms p99 8.654 ms max 20.737 ms
mean 2.366 ms, last body 262 bytes
```

The server process reported 16.7 MB resident after those requests.

The request median includes the scrape, the HTTP stack, the JSON encoding, the
loopback round trip and the Python client. It ran at a lower process count than
the scrape benchmark above, so the difference between 2.159 ms and 1.447 ms is
not a clean measure of HTTP overhead. The p99 and maximum include scheduler
noise from the rest of the machine.

An earlier request run at 468 visible processes measured p50 1.437 ms, p99
3.415 ms, mean 1.587 ms and 16.7 MB resident. The 1.4 to 2.2 ms range is the
spread observed on this host across about 100 processes and changing load.

## Scope

This is a single-host, single-client measurement, not a load test. It does not
establish throughput under concurrency, behaviour with thousands of PIDs, or
memory growth over days. The collector mutex serialises scrapes, so concurrent
requests queue rather than run in parallel.

## Repeat

```sh
go test -run '^$' -bench . -benchtime=2s -count=5 ./internal/telemetry
```

```sh
go build -o /tmp/procstatd ./...
SYSMON_ADDR=127.0.0.1:18080 /tmp/procstatd &
```

Then run the Python block above against the same address. The scrape benchmark
and the live procfs test skip themselves when `/proc` is not readable.
