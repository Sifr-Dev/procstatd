# Benchmarks

One `GET /api/sysmon` per request against the real `/proc`, 200 sequential
requests from Python `urllib`, server and client on the same host.

- **Machine:** AMD Ryzen 7 7435HS (8 cores, 16 threads), 15 GiB RAM, Linux
  7.3.6-zen1-1-zen. Go 1.27.4, default `go build`.
- **Workload:** a 262-byte JSON snapshot with 426 visible processes.
- **Method:** wall clock around a full request and response, no discarded warm
  up, one client with no concurrency.

```text
n=200 p50 1.441 ms p99 2.629 ms max 15.494 ms
mean 1.550 ms
server RSS 18.2 MB
```

Most of a request is the process-directory scan. This is a single-host,
single-client measurement, not a load test.

To repeat it:

```sh
go build ./...
./procstatd &
python3 - <<'PY'
import statistics, time, urllib.request
url = "http://127.0.0.1:8080/api/sysmon"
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
ps -o rss= -p "$(pgrep -f 'procstatd$' | head -1)" | awk '{printf "server RSS %.1f MB\n", $1/1024}'
```
