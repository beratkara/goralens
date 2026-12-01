//go:build !amd64 && !arm64

package goralens

import (
	"bytes"
	"runtime"
	"strconv"
)

// goroutineID parses the goroutine's number from its stack header on architectures without a
// register read of g.
func goroutineID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	b := bytes.TrimPrefix(buf[:n], []byte("goroutine "))
	if i := bytes.IndexByte(b, ' '); i > 0 {
		b = b[:i]
	}
	id, _ := strconv.ParseUint(string(b), 10, 64)
	return id
}
