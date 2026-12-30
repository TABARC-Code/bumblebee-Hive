//go:build unix

package main

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestExplicitRootDoesNotBlockOnFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(path, 0600); err != nil {
		t.Skipf("cannot create FIFO: %v", err)
	}
	if err := validateExplicitRoot(path); err == nil {
		t.Fatal("expected non-directory root to be rejected")
	}
}
