//go:build !unix

package readlimit

import (
	"fmt"
	"os"
)

// OpenNonblocking checks the expected broad filesystem types before opening.
// Other platforms do not expose Unix O_NONBLOCK via os.OpenFile.
func OpenNonblocking(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("unsupported file type: %s", path)
	}
	return os.Open(path)
}
