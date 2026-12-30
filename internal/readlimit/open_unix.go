//go:build unix

package readlimit

import (
	"os"
	"syscall"
)

// OpenNonblocking avoids waiting for a writer when a path is a named pipe.
// The caller still checks the type on the opened descriptor.
func OpenNonblocking(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
