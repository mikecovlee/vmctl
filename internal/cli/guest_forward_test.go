package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vmctl/internal/config"
	"vmctl/internal/docker"
	"vmctl/internal/state"
	"vmctl/internal/vm"
)

func TestGuestForwardCommandsPreserveIsolation(t *testing.T) {
	root := t.TempDir()
	iso := filepath.Join(root, "input.iso")
	if err := os.WriteFile(iso, []byte("media"), 0600); err != nil {
		t.Fatal(err)
	}
	spec, err := config.Parse(strings.NewReader(`{"apiVersion":"v1alpha1","name":"demo","resources":{"cpu":1,"memoryMiB":512,"diskGiB":2},"media":{"iso":"` + iso + `"}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := vm.Manager{Store: state.Store{Root: filepath.Join(root, "state")}, Docker: docker.Client{Binary: "/bin/true"}}
	if _, err := m.Create(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docker"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root)
	run := func(args ...string) ([]byte, error) {
		var output bytes.Buffer
		command := New()
		command.SetOut(&output)
		command.SetArgs(append([]string{"--state-dir", m.Store.Root, "network", "guest-forward"}, args...))
		err := command.ExecuteContext(context.Background())
		return output.Bytes(), err
	}
	if _, err := run("add", "demo", "--port", "8088", "--target-port", "8080"); err != nil {
		t.Fatal(err)
	}
	data, err := run("list", "demo")
	if err != nil {
		t.Fatal(err)
	}
	var rules []config.GuestForward
	if err := json.Unmarshal(data, &rules); err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || rules[0] != (config.GuestForward{Address: "10.0.2.250", Port: 8088, Target: "127.0.0.1", TargetPort: 8080}) {
		t.Fatalf("unexpected rules: %+v", rules)
	}
	if _, err := run("remove", "demo", "--port", "8088"); err != nil {
		t.Fatal(err)
	}
	n, err := m.Network(context.Background(), "demo")
	if err != nil || n.Mode != "isolated" || len(n.GuestForwards) != 0 {
		t.Fatalf("unexpected network: %+v %v", n, err)
	}
}
