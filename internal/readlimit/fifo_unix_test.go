//go:build unix

package readlimit

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestReadBoundedDoesNotBlockOnFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "package-lock.json")
	if err := syscall.Mkfifo(path, 0600); err != nil {
		t.Skipf("cannot create FIFO: %v", err)
	}
	if _, err := ReadBounded(path, 1024, nil); err == nil {
		t.Fatal("expected non-regular file to be rejected")
	}
}
