package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMainExitsNonZeroWhenConfigCannotBeLoaded(t *testing.T) {
	if os.Getenv("CDNINFO_FATAL_TEST_CHILD") == "1" {
		os.Args = []string{"cdninfo", "--config-file", filepath.Join(t.TempDir(), "missing.yaml")}
		main()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMainExitsNonZeroWhenConfigCannotBeLoaded$")
	cmd.Env = append(os.Environ(), "CDNINFO_FATAL_TEST_CHILD=1")
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected child process to exit with an error; output: %s", output)
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("child exit = %v, want exit code 1; output: %s", err, output)
	}
	if !strings.Contains(string(output), "Failed to load the config") {
		t.Fatalf("child output does not contain the logged error: %s", output)
	}
}
