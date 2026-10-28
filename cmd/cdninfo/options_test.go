package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/winezer0/slogs"
)

func TestInitLoggerWritesDebugLogToFile(t *testing.T) {
	slogs.SetDefault(nil)
	logPath := filepath.Join(t.TempDir(), "cdninfo.log")
	if err := initLogger("info", logPath, "off"); err != nil {
		t.Fatalf("initLogger returned an error: %v", err)
	}
	t.Cleanup(func() { _ = slogs.CloseAll() })
	slogs.Debug("logger file output test")
	if err := slogs.CloseAll(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(data), "logger file output test") {
		t.Fatalf("log file does not contain the debug message: %s", data)
	}
}
