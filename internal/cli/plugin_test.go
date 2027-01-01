package cli

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"akproxy/internal/control"
	"akproxy/internal/desktop"
	"akproxy/internal/plugins"
)

func TestPluginListCommand(t *testing.T) {
	root := isolatedCLI(t)
	for _, line := range []string{"plugin", "plugins", "plugin list"} {
		if !strings.Contains(invoke(t, 1, strings.Fields(line)...), "SERVICE_NOT_RUNNING") {
			t.Fatal(line)
		}
	}
	if !strings.Contains(invoke(t, 0, "plugin", "list", "--help"), "connected host") {
		t.Fatal("missing plugin help")
	}
	invoke(t, 2, "plugin", "list", "extra")
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("offline query created state")
	}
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
	srv := httptest.NewServer(control.RemoteAPI("test-only", control.Handler{Runtime: rt, Mode: "server"}))
	defer srv.Close()
	if got := invoke(t, 0, "plugin", "--json"); got != "[]\n" {
		t.Fatal(got)
	}
	if got := invoke(t, 1, "--server", srv.URL, "plugins", "--json"); !strings.Contains(got, "REMOTE_AUTH_FAILED") {
		t.Fatal(got)
	}
	t.Setenv("AKPROXY_WEB_TOKEN", "test-only")
	dir := filepath.Join(root, "plugins")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	const state = `{"Version":1,"Salt":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=","Prefer":{},"Entries":[
		{"Meta":{"package":"example","version":"1.2.3\u001b[31m"},"Off":true,"Options":{"key":"private-option"},"Credentials":{"provider":{"token":"private-credential"}}},
		{"Meta":{"package":"removed"},"Removed":true}]}`
	file := filepath.Join(dir, "state.json")
	if err := os.WriteFile(file, []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
	for _, server := range []string{"", srv.URL} {
		t.Setenv("AKPROXY_SERVER", server)
		got := invoke(t, 0, "--json", "plugin", "list")
		var items []map[string]any
		if json.Unmarshal([]byte(got), &items) != nil || len(items) != 1 || len(items[0]) != 4 || items[0]["package"] != "example" || items[0]["enabled"] != false || items[0]["loaded"] != false || strings.Contains(got, "private") {
			t.Fatal(got)
		}
		if got := invoke(t, 0, "plugins", "--lang", "en"); got != "example  1.2.3  disabled\n" {
			t.Fatalf("unexpected terminal output %q", got)
		}
	}
	if raw, err := os.ReadFile(file); err != nil || string(raw) != state {
		t.Fatal("query changed plugin state")
	}
	if err := os.WriteFile(file, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, server := range []string{"", srv.URL} {
		t.Setenv("AKPROXY_SERVER", server)
		var e desktop.AppError
		got := invoke(t, 1, "plugins", "--json")
		if json.Unmarshal([]byte(got), &e) != nil || e.Code != desktop.ErrCodePlugin {
			t.Fatal(got)
		}
	}
}

func TestPluginListResults(t *testing.T) {
	var out bytes.Buffer
	c := commandLine{out: &out, lang: "zh-CN"}
	if err := c.printPlugins(nil); err != nil || out.String() != "尚未安装插件\n" {
		t.Fatal(err, out.String())
	}
	out.Reset()
	rows := []plugins.Summary{{Package: "a", Version: "1", Enabled: true, Loaded: true}, {Package: "b", Version: "2", Enabled: true}}
	if err := c.printPlugins(rows); err != nil || out.String() != "a  1  已加载\nb  2  已启用但未加载\n" {
		t.Fatal(err, out.String())
	}
}
