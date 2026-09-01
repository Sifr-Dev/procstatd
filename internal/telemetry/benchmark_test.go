package telemetry

import (
	"runtime"
	"testing"
)

// BenchmarkCollectRealProc measures one complete scrape of the live procfs:
// /proc/stat, /proc/meminfo, /proc/uptime and one stat per visible PID. It
// skips when procfs is not available.
func BenchmarkCollectRealProc(b *testing.B) {
	if runtime.GOOS != "linux" {
		b.Skip("procfs is Linux only")
	}

	collector := NewCollector(defaultProcRoot)
	if _, err := collector.Collect(); err != nil {
		b.Skipf("live procfs unavailable: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := collector.Collect(); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCountProcessesRealProc isolates the process-directory scan, which is
// one directory read plus one stat per visible PID.
func BenchmarkCountProcessesRealProc(b *testing.B) {
	if runtime.GOOS != "linux" {
		b.Skip("procfs is Linux only")
	}

	if _, err := countProcesses(defaultProcRoot); err != nil {
		b.Skipf("live procfs unavailable: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := countProcesses(defaultProcRoot); err != nil {
			b.Fatal(err)
		}
	}
}
