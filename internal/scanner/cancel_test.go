package scanner

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/perplexityai/bumblebee/internal/output"
)

func TestRunReportsCancellationThatSkippedWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Run(ctx, Config{
		Roots:   []Root{{Path: t.TempDir()}},
		Emitter: output.New(io.Discard, io.Discard, "test"),
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}
