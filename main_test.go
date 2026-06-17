package main

import (
	"net"
	"testing"
)

func TestListenAddressDefaultsToLoopback(t *testing.T) {
	t.Setenv("SYSMON_ADDR", "")

	address := environmentOrDefault("SYSMON_ADDR", defaultListenAddress)
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("split %q: %v", address, err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		t.Fatalf("default listen host %q is not a loopback address", host)
	}
	if port != "8080" {
		t.Fatalf("default listen port = %q, want 8080", port)
	}

	// Bind the same host on an ephemeral port so the test does not depend on
	// 8080 being free.
	listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		t.Fatalf("listen on %s: %v", host, err)
	}
	defer listener.Close()

	boundHost, _, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatalf("split bound address: %v", err)
	}
	boundIP := net.ParseIP(boundHost)
	if boundIP == nil || !boundIP.IsLoopback() {
		t.Fatalf("bound host %q is not a loopback address", boundHost)
	}
}

func TestListenAddressCanBeOverridden(t *testing.T) {
	t.Setenv("SYSMON_ADDR", "127.0.0.1:9091")

	if got := environmentOrDefault("SYSMON_ADDR", defaultListenAddress); got != "127.0.0.1:9091" {
		t.Fatalf("listen address = %q, want 127.0.0.1:9091", got)
	}
}
