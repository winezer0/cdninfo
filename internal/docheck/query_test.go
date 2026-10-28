package docheck

import (
	"path/filepath"
	"testing"

	"github.com/winezer0/ipinfo/pkg/iplocate"
	"github.com/winezer0/ipinfo/pkg/queryip"
)

func TestQueryIPInfoReturnsDatabaseInitializationError(t *testing.T) {
	got, err := QueryIPInfo(&queryip.IPDbConfig{AsnIpvxDb: filepath.Join(t.TempDir(), "missing.mmdb")}, nil)
	if err == nil {
		t.Fatal("expected database initialization error")
	}
	if got != nil {
		t.Fatalf("expected no results on initialization failure, got %v", got)
	}
}

func TestConvertIPLocationsToMap(t *testing.T) {
	locations := []queryip.IPLocation{
		{
			IP:       "1.1.1.1",
			IPLocate: &iplocate.IPLocate{Location: "AU"},
		},
		{
			IP:       "8.8.8.8",
			IPLocate: nil,
		},
	}

	got := convertIPLocationsToMap(locations)
	if len(got) != 2 {
		t.Fatalf("convert result size mismatch, got=%d", len(got))
	}

	if v, ok := got[0]["1.1.1.1"]; !ok || v != "AU" {
		t.Fatalf("unexpected first map, got=%v", got[0])
	}

	if v, ok := got[1]["8.8.8.8"]; !ok || v != "" {
		t.Fatalf("unexpected second map, got=%v", got[1])
	}
}
