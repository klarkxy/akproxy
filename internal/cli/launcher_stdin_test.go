package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"testing"

	"akproxy/internal/control"
)

func TestLauncherTokenStdin(t *testing.T) {
	const payload = "prompt\r\nsecond line\n\x00tail"
	if os.Getenv("AKPROXY_TEST_STDIN_CHILD") == "1" {
		got, err := io.ReadAll(os.Stdin)
		if err != nil || string(got) != payload {
			os.Exit(42)
		}
		os.Exit(0)
	}
	root := isolatedCLI(t)
	serveCLI(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(control.Access{BaseURL: "http://127.0.0.1:8317", ClientKey: "test", Models: []string{"gpt-test"}})
	})
	t.Setenv("AKPROXY_WEB_TOKEN", "")
	oldStart, oldPi := start, piUserDir
	t.Cleanup(func() { start, piUserDir = oldStart, oldPi })
	piUserDir = func() string { return root }
	start = func(l Launch) error {
		if l.Dir != "" {
			defer os.RemoveAll(l.Dir)
		}
		child := exec.Command(os.Args[0], "-test.run=^TestLauncherTokenStdin$")
		child.Env = append(os.Environ(), "AKPROXY_TEST_STDIN_CHILD=1")
		child.Stdin = os.Stdin
		return child.Run()
	}
	for _, name := range agents {
		t.Run(name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			_, err = io.WriteString(w, "web-test\r\n"+payload)
			w.Close()
			if err != nil {
				t.Fatal(err)
			}
			old := os.Stdin
			os.Stdin = r
			defer func() { os.Stdin = old }()
			invoke(t, 0, "--token-stdin", name)
		})
	}
}
