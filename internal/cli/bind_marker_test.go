package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bind names the archive marker gtstore.json.gz, and the store it marks
// answers queries and summaries.
func TestBindWritesGtstoreMarker(t *testing.T) {
	base := filepath.Join(t.TempDir(), "cohort")
	runVcf(t, "convert", "--out", filepath.Join(base, "chr1"), "testdata/multi_chr1.vcf")
	runVcf(t, "convert", "--out", filepath.Join(base, "chr2"), "testdata/multi_chr2.vcf")
	runVcf(t, "bind", base)

	if _, err := os.Stat(filepath.Join(base, "gtstore.json.gz")); err != nil {
		t.Fatalf("bind did not write gtstore.json.gz: %v", err)
	}
	if got := dataRowsOnly(runVcf(t, "query", "--variant", "chr2", base)); got == "" {
		t.Error("query against the bound store returned no rows")
	}
	if out := runVcf(t, "summary", base); !strings.Contains(out, "volumes") {
		t.Errorf("summary of the bound store:\n%s", out)
	}
}
