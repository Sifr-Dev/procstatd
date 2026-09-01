package telemetry

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// TestCollectLiveProc checks the parsers against the live kernel procfs, which
// is the format the fixtures approximate. It skips when procfs is not readable
// so the suite still runs in sandboxes without /proc.
func TestCollectLiveProc(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("procfs is Linux only")
	}
	for _, name := range []string{"stat", "meminfo", "uptime"} {
		if _, err := os.Stat(filepath.Join(defaultProcRoot, name)); err != nil {
			t.Skipf("live procfs unavailable: %v", err)
		}
	}

	collector := NewCollector(defaultProcRoot)
	first, err := collector.Collect()
	if err != nil {
		t.Fatalf("first live Collect() error = %v", err)
	}
	if first.CPU.Status != CPUStatusWarmingUp {
		t.Fatalf("first live CPU status = %q, want %q", first.CPU.Status, CPUStatusWarmingUp)
	}
	if first.CPU.UsagePercent != nil {
		t.Fatalf("first live CPU usage = %v, want nil", first.CPU.UsagePercent)
	}
	if first.Memory.TotalBytes == 0 {
		t.Fatal("live MemTotal is zero")
	}
	if first.Memory.AvailableBytes > first.Memory.TotalBytes {
		t.Fatalf("live MemAvailable %d exceeds MemTotal %d", first.Memory.AvailableBytes, first.Memory.TotalBytes)
	}
	if first.Memory.UsedBytes != first.Memory.TotalBytes-first.Memory.AvailableBytes {
		t.Fatalf("live used bytes = %d, want total minus available", first.Memory.UsedBytes)
	}
	if first.Processes < 1 {
		t.Fatalf("live process count = %d, want at least 1", first.Processes)
	}
	if first.SystemUptimeSeconds <= 0 {
		t.Fatalf("live uptime = %f, want a positive value", first.SystemUptimeSeconds)
	}
	if first.CollectedAt.IsZero() || first.CollectedAt.Location() != time.UTC {
		t.Fatalf("live collection time = %v, want a non-zero UTC timestamp", first.CollectedAt)
	}

	second, err := collector.Collect()
	if err != nil {
		t.Fatalf("second live Collect() error = %v", err)
	}
	switch second.CPU.Status {
	case CPUStatusAvailable:
		if second.CPU.UsagePercent == nil {
			t.Fatal("live CPU status is available with a nil percentage")
		}
		if *second.CPU.UsagePercent < 0 || *second.CPU.UsagePercent > 100 {
			t.Fatalf("live CPU usage = %f, want 0 through 100", *second.CPU.UsagePercent)
		}
	case CPUStatusUnchanged:
		if second.CPU.UsagePercent != nil {
			t.Fatalf("live unchanged CPU usage = %v, want nil", second.CPU.UsagePercent)
		}
	case CPUStatusReset:
		if second.CPU.UsagePercent != nil {
			t.Fatalf("live reset CPU usage = %v, want nil", second.CPU.UsagePercent)
		}
	default:
		t.Fatalf("second live CPU status = %q, want %q, %q or %q", second.CPU.Status, CPUStatusAvailable, CPUStatusUnchanged, CPUStatusReset)
	}
}
