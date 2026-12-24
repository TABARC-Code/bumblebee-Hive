package yarn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/perplexityai/bumblebee/internal/model"
)

func TestScanLockfileKeepsEntriesBeforeOverlongLine(t *testing.T) {
	p := filepath.Join(t.TempDir(), "yarn.lock")
	body := "left-pad@^1.3.0:\n  version \"1.3.0\"\n\n" + strings.Repeat("x", 4*1024*1024+1) + "\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var got []model.Record
	s := &Scanner{MaxFileSize: 8 << 20, Emit: func(r model.Record) { got = append(got, r) }}
	if err := s.ScanLockfile(p, model.Record{}); err == nil {
		t.Fatal("expected the scanner error to be reported")
	}
	if len(got) != 1 || got[0].PackageName != "left-pad" {
		t.Fatalf("records = %+v, want left-pad", got)
	}
}
