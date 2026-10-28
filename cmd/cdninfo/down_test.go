package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/winezer0/downutils"
)

func TestDownloadDbFiles(t *testing.T) {
	const content = "test database contents"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(content))
	}))
	defer server.Close()

	outputDir := t.TempDir()
	items := []downutils.DownItem{{
		Module:       ModuleCDNSource,
		FileName:     "sources.json",
		DownloadURLs: []string{server.URL},
		Enable:       true,
	}}

	paths, err := downloadDbFiles(items, outputDir, false, "")
	if err != nil {
		t.Fatalf("downloadDbFiles returned an error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(outputDir, "sources.json"))
	if err != nil {
		t.Fatalf("read downloaded file: %v", err)
	}
	if string(data) != content {
		t.Fatalf("downloaded contents = %q, want %q", data, content)
	}
	if paths.CdnSource != filepath.Join(outputDir, "sources.json") {
		t.Fatalf("CDN source path = %q", paths.CdnSource)
	}
}
