package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRuntimeEntrypointReapsRelayChildren(t *testing.T) {
	tools := t.TempDir()
	cat, err := os.ReadFile("/bin/cat")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tools, "qemu-system-x86_64"), cat, 0700); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join("..", "runtime", "entrypoint.sh"))
	if err != nil {
		t.Fatal(err)
	}
	entrypoint := filepath.Join(tools, "entrypoint.sh")
	if err := os.WriteFile(entrypoint, source, 0700); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(entrypoint, "qemu-system-x86_64", "/proc/self/status")
	command.Env = append(command.Environ(), "PATH="+tools+":"+os.Getenv("PATH"))
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("entrypoint failed: %v %s", err, output)
	}
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[0] != "SigIgn:" {
			continue
		}
		mask, err := strconv.ParseUint(fields[1], 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		if mask&(1<<16) == 0 {
			t.Fatalf("guest relay children stay unreaped: %q", line)
		}
		return
	}
	t.Fatalf("signal status missing: %q", output)
}
