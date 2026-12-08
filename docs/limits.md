# Limits

**English** | [العربية](ar/limits.md)

## Platform

procstatd reads Linux procfs. The parsers are written against the Linux file
formats, and the service is only meaningful on a Linux host. The module builds
on another operating system because there are no build tags, but the collector
will fail to open `/proc/stat` and `/api/sysmon` will answer `503`. `/health`
still answers `200` because it does not read procfs.

Every input is required. A missing or unreadable `/proc/stat`, `/proc/meminfo`
or `/proc/uptime`, a malformed aggregate CPU line, a missing `MemTotal`,
`MemAvailable` or `Cached`, or a non-finite uptime fails the whole scrape. The
response is `503` with `telemetry_unavailable`; the detailed error is logged,
not returned. There is no partial snapshot and no fallback value.

## CPU

The percentage is aggregate across all CPUs visible in the `cpu` line. It is not
per core and not per process. Busy time is total time minus idle and iowait, so
iowait is treated as not busy and steal is treated as busy. Guest time is
already included in user and nice by Linux and is not counted twice.

The figure is a delta between consecutive requests. Its window is whatever time
passed between those requests, from microseconds to minutes. There is no fixed
sampling interval and no smoothing. A fast poll can return `unchanged` with a
null percentage even on a busy host, and a slow poll returns an average over the
whole interval.

A counter that moves backwards produces `counter_reset` and a null percentage.
The invalid delta is discarded and the new counters become the baseline. The
next request can return `available` again.

## Memory

`MemAvailable` is the kernel's estimate of memory available for a new workload
without swapping. `used_bytes` is `MemTotal - MemAvailable`, which is not the
same as resident anonymous memory. `cache_bytes` is the sum of `Buffers`,
`Cached` and `SReclaimable`, a useful cache indicator, not a complete model of
page cache, shared memory, slab or swap.

Swap is not reported. There is no per-cgroup memory usage, no RSS per process
and no pressure stall information.

## cgroups v1 and v2

procstatd does not read cgroup accounting. It reads `/proc` only.

On a cgroup v1 host, limits and usage live under controller mounts such as
`/sys/fs/cgroup/memory/memory.limit_in_bytes`, `memory.usage_in_bytes` and
`/sys/fs/cgroup/cpu/cpu.cfs_quota_us`. A cgroup v2 host uses a unified hierarchy
with files such as `/sys/fs/cgroup/memory.max`, `memory.current` and
`cpu.max`. None of these are opened.

The consequence is that inside a container, `/proc/meminfo` and `/proc/stat`
usually describe the host, not the cgroup. A container limited to 512 MiB can
report the host's 16 GiB total and a host-wide CPU percentage. A container
limited to two CPUs can report all host cores. procstatd will not warn about
this because it has no cgroup context to compare against.

lxcfs can mount virtualised copies of `/proc/meminfo`, `/proc/stat` and
`/proc/uptime` into a container. When it does, procstatd reports those
virtualised values because it reads the paths it was given. That is a property
of the mount, not detection inside procstatd.

There is no configuration for a cgroup path.

## Containers and namespaces

There is no container detection. The process does not inspect `/.dockerenv`,
`/run/.containerenv`, `/proc/1/cgroup`, `/proc/self/cgroup` or mountinfo, and it
does not label its output with a runtime.

The numbers follow the namespaces and mounts visible to the process:

- **Process count** follows the PID namespace. In a container with its own PID
  namespace it counts the processes in that namespace, plus any host processes
  visible through the procfs mount.
- **CPU and memory** follow the procfs mount. With the default host `/proc`
  mounted, they are host-wide even when the process is in a container.
- **Uptime** follows the procfs mount and normally reports host uptime, not
  container start time.

Running procstatd in a container therefore works, but the result is only as
container-scoped as the procfs that was mounted into it.

## Per-process and per-request cost

Every `/api/sysmon` request performs a full scrape. There is no cache and no
background sampler.

The process count is the dominant cost. The collector reads the procfs root
directory once, which allocates one directory entry per visible name, then calls
`Info()` on every numeric entry. On Linux that is a stat call per visible PID. The
number of syscalls and allocations therefore grows linearly with the number of
visible process directories.

On the machine in [benchmarks.md](benchmarks.md), one scrape took a median 1.447
ms with 671 visible processes. The process scan alone took 1.389 ms, or 96
percent of the scrape, and allocated about 246 KB. The full scrape allocated
about 259 KB and 3614 objects. An earlier run at 457 to 464 processes took 0.997
ms, so the cost tracks the visible process count. A host with several thousand
visible processes will pay proportionally more per request.

The collector mutex serialises scrapes, so concurrent requests queue behind each
other rather than interleaving counter updates. There is no request rate limit
and no authentication, so any client that can reach the listener can force a
full scrape per request.

## HTTP and exposure

The default listen address is `127.0.0.1:8080`. The origin allowlist controls
browser reads through CORS; it does not authenticate clients and does not stop
non-browser requests. There is no TLS, token, mTLS, rate limiting or request
logging beyond startup, shutdown and collection errors.

The service runs in the foreground and has no systemd unit, container image or
supervisor integration. It stops cleanly on SIGINT and SIGTERM with a 10 second
drain.

## Deliberate omissions

- No Prometheus or OpenMetrics endpoint.
- No per-core, per-process, disk, network, GPU or thermal metrics.
- No history, ring buffer or time-series storage.
- No alerting, thresholds or health scoring.
- No remote collection or federation.
- No write API and no configuration file. Environment variables only.
