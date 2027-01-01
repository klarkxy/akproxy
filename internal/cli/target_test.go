package cli

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"akproxy/internal/control"
	"akproxy/internal/desktop"
)

func TestManagementTarget(t *testing.T) {
	root := isolatedCLI(t)
	host, err := control.Acquire(root, "desktop")
	if err != nil {
		t.Fatal(err)
	}
	defer host.Release()
	rt, err := desktop.NewRuntime(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Shutdown()
	if err := host.Serve(control.Handler{Runtime: rt, Mode: "desktop"}); err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	server := httptest.NewServer(control.RemoteAPI("test-only", control.Handler{Runtime: rt, Mode: "server"}))
	defer server.Close()
	t.Setenv("AKPROXY_WEB_TOKEN", "test-only")
	check := func(mode string, args ...string) {
		t.Helper()
		var got control.Status
		raw := invoke(t, 0, append(args, "--json")...)
		if err := json.Unmarshal([]byte(raw), &got); err != nil || got.Mode != mode {
			t.Fatalf("expected %s status, got %q", mode, raw)
		}
	}
	check("desktop", "status")
	check("server", "status", "--server", server.URL)
	t.Setenv("AKPROXY_SERVER", server.URL)
	check("server", "status")
	t.Setenv("AKPROXY_WEB_TOKEN", "wrong")
	if !strings.Contains(invoke(t, 1, "status", "--json"), "REMOTE_AUTH_FAILED") {
		t.Fatal("remote authentication failure lost")
	}
	for _, args := range [][]string{{"--server=", "status"}, {"status", "--server", " "}} {
		assertTargetUsage(t, args...)
	}
	t.Setenv("AKPROXY_SERVER", "")
	assertTargetUsage(t, "--token-stdin", "status")
	assertTargetUsage(t, "status", "--token-env", "VAR")
	assertTargetUsage(t, "--server=", "setting", "set", "service.port", "8888")
}

func assertTargetUsage(t *testing.T, args ...string) {
	t.Helper()
	var e desktop.AppError
	raw := invoke(t, 2, append([]string{"--json"}, args...)...)
	if json.Unmarshal([]byte(raw), &e) != nil || e.Code != "CLI_USAGE" {
		t.Fatalf("%v: %s", args, raw)
	}
}
