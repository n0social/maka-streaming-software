package relay

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeRelayHealthRequiresToken(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"0.1.1"}`))
	}))
	defer srv.Close()

	probe := ProbeRelayHealth(context.Background(), srv.Client(), srv.URL)
	if probe.OK {
		t.Fatal("expected fail without token")
	}
	if probe.HasToken {
		t.Fatal("HasToken")
	}
}

func TestProbeRelayHealthOK(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"0.1.1","relayToken":"tok"}`))
	}))
	defer srv.Close()

	probe := ProbeRelayHealth(context.Background(), srv.Client(), srv.URL)
	if !probe.OK || !probe.HasToken || probe.Version != "0.1.1" {
		t.Fatalf("probe %#v", probe)
	}
}

func TestCheckRestartCounter(t *testing.T) {
	t.Parallel()
	ok, detail := CheckRestartCounter(0)
	if !ok || detail == "" {
		t.Fatalf("zero: ok=%v detail=%q", ok, detail)
	}
	ok, detail = CheckRestartCounter(maxAutoRestarts)
	if ok {
		t.Fatalf("exhausted should fail: %q", detail)
	}
	ok, _ = CheckRestartCounter(2)
	if !ok {
		t.Fatal("mid-budget should pass")
	}
}

func TestCheckRelayListenPortConflict(t *testing.T) {
	t.Parallel()
	ok, detail := CheckRelayListenPort("ready", 100, OrphanRelayReport{
		PortConflict:    true,
		PortListenerPid: 200,
	})
	if ok || detail == "" {
		t.Fatalf("conflict: ok=%v detail=%q", ok, detail)
	}
}

func TestCheckRelayListenPortForeignListenerBeforeStart(t *testing.T) {
	t.Parallel()
	ok, _ := CheckRelayListenPort("stopped", 0, OrphanRelayReport{PortListenerPid: 42})
	if ok {
		t.Fatal("foreign listener should fail when owned pid 0")
	}
}

func TestBuildRelaySelfChecksAllGreen(t *testing.T) {
	t.Parallel()
	checks := BuildRelaySelfChecks(SelfCheckInput{
		EntryPath:  "/relay/src/index.mjs",
		NodeOK:     true,
		NodeDetail: "/node/node.exe",
		Snapshot: Snapshot{
			Lifecycle: "ready",
			Restarts:  0,
		},
		OwnedPID: 999,
		Orphan:   OrphanRelayReport{PortListenerPid: 999},
		Health: HealthProbe{
			OK:       true,
			Detail:   "HTTP 200 relayToken OK",
			HasToken: true,
		},
		StudioOpen: true,
	})
	if !VerifyChecksOK(checks) {
		for _, c := range checks {
			if !c.Ok {
				t.Fatalf("check %s: %s", c.Name, c.Detail)
			}
		}
	}
	names := map[string]bool{}
	for _, c := range checks {
		names[c.Name] = true
	}
	for _, want := range []string{"relay-health", "relay-port", "relay-restarts", "relay-orphans"} {
		if !names[want] {
			t.Fatalf("missing %s", want)
		}
	}
}

func TestDefaultPortIs38473(t *testing.T) {
	t.Parallel()
	if DefaultPort != 38473 {
		t.Fatalf("DefaultPort %d", DefaultPort)
	}
	if BaseURL != "http://127.0.0.1:38473" {
		t.Fatalf("BaseURL %q", BaseURL)
	}
}
