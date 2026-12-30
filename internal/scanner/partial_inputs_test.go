package scanner

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/perplexityai/bumblebee/internal/output"
)

func TestRunReportsMalformedInputWithoutDiscardingGoodRecords(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "bad", "package-lock.json"), "not-json")
	writeFile(t, filepath.Join(root, "good", "package-lock.json"),
		`{"lockfileVersion":3,"packages":{"node_modules/lodash":{"version":"4.17.21"}}}`)
	var records, diagnostics bytes.Buffer
	res, err := Run(context.Background(), Config{
		Roots:   []Root{{Path: root}},
		Emitter: output.New(&records, &diagnostics, "test"),
	})
	if err == nil || !strings.Contains(err.Error(), "1 inventory input(s)") {
		t.Fatalf("expected an incomplete inventory error, got %v", err)
	}
	if res.RecordsEmitted != 1 || !strings.Contains(records.String(), "lodash") || !strings.Contains(diagnostics.String(), "bad") {
		t.Fatalf("good records or diagnostics lost: %+v", res)
	}
}
