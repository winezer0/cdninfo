package generate

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/winezer0/cdninfo/internal/analyzer"
	"github.com/winezer0/cdninfo/pkg/fileutils"
)

func getTestDBPath(dbname string) string {
	_, currentFile, _, _ := runtime.Caller(0)
	projectRoot := filepath.Join(filepath.Dir(currentFile), "..", "..")
	return filepath.Join(projectRoot, "assets", dbname)
}

func assertFileWritten(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected output file %q: %v", path, err)
	}
	if info.Size() == 0 {
		t.Fatalf("expected output file %q to be non-empty", path)
	}
}

func TestAddDataToCdnCategory(t *testing.T) {
	sourceData := analyzer.NewEmptyCDNData()
	if err := analyzer.AddDataToCdnDataCategory(sourceData, analyzer.CategoryCDN, analyzer.FieldASN, "test-provider", []string{"AS64500"}); err != nil {
		t.Fatal(err)
	}
	if err := analyzer.AddDataToCdnDataCategory(sourceData, analyzer.CategoryCDN, analyzer.FieldIP, "test-provider", []string{"192.0.2.1"}); err != nil {
		t.Fatal(err)
	}
	if err := analyzer.AddDataToCdnDataCategory(sourceData, analyzer.CategoryCDN, analyzer.FieldCNAME, "test-provider", []string{"cdn.example.test"}); err != nil {
		t.Fatal(err)
	}
	if got := sourceData.CDN.ASN["test-provider"]; len(got) != 1 || got[0] != "AS64500" {
		t.Fatalf("unexpected ASN data: %v", got)
	}
	if got := sourceData.CDN.IP["test-provider"]; len(got) != 1 || got[0] != "192.0.2.1" {
		t.Fatalf("unexpected IP data: %v", got)
	}
	if got := sourceData.CDN.CNAME["test-provider"]; len(got) != 1 || got[0] != "cdn.example.test" {
		t.Fatalf("unexpected CNAME data: %v", got)
	}

	output := filepath.Join(t.TempDir(), "sources.json")
	if err := fileutils.WriteJson(output, *sourceData); err != nil {
		t.Fatal(err)
	}
	assertFileWritten(t, output)
}

func TestMergeSameData(t *testing.T) {
	cloudYamlTransData := TransferCloudKeysYaml(getTestDBPath("cloud_keys.yml"))
	cdnYamlTransData := TransferCdnDomainsYaml(getTestDBPath("cdn.yml"))
	sourceData := TransferPDCdnCheckJson(getTestDBPath("sources_foreign.json"))
	sourceChina := TransferPDCdnCheckJson(getTestDBPath("sources_china.json"))

	sourceMerge, err := analyzer.MergeCdnDataList(*sourceData, *sourceChina, *cdnYamlTransData, *cloudYamlTransData)
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "sources.json")
	if err := fileutils.WriteJson(output, sourceMerge); err != nil {
		t.Fatal(err)
	}
	assertFileWritten(t, output)
}

func TestTransferProviderYAML(t *testing.T) {
	providerData := TransferProviderYAML(getTestDBPath("provider_foreign.yaml"))
	output := filepath.Join(t.TempDir(), "provider.json")
	if err := fileutils.WriteJson(output, *providerData); err != nil {
		t.Fatal(err)
	}
	assertFileWritten(t, output)
}

func TestMergeChinaCdnData(t *testing.T) {
	sourceChina := TransferPDCdnCheckJson(getTestDBPath("sources_china.json"))
	sourceForeign := TransferPDCdnCheckJson(getTestDBPath("sources_foreign.json"))
	sourceMerge, err := analyzer.MergeCdnDataList(*sourceChina, *sourceForeign)
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "sources_china.json")
	if err := fileutils.WriteJson(output, sourceMerge); err != nil {
		t.Fatal(err)
	}
	assertFileWritten(t, output)
}

func TestGenEmptyCdnData(t *testing.T) {
	cdnData := analyzer.NewEmptyCDNData()
	if cdnData.CDN.IP == nil || cdnData.CDN.ASN == nil || cdnData.WAF.CNAME == nil || cdnData.CLOUD.KEYS == nil {
		t.Fatal("expected all category maps to be initialized")
	}
	output := filepath.Join(t.TempDir(), "sources_added.json")
	if err := fileutils.WriteJson(output, cdnData); err != nil {
		t.Fatal(err)
	}
	assertFileWritten(t, output)
}
