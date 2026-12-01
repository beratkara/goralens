//go:build amd64 || arm64

package goralens

// getg returns the address of the running goroutine's runtime g, read from its register (TLS on
// amd64, R28 on arm64). It identifies the goroutine only while it runs: the runtime reuses a
// finished goroutine's g, so every binding must be removed by the goroutine that made it, which
// the deferred unbind in StartBatch and Suppress does.
func getg() uintptr

// goroutineID identifies the calling goroutine for the batch bindings. Reading the g pointer
// costs a few nanoseconds; the runtime.Stack parse it replaces took microseconds and a global
// lock on every request.
func goroutineID() uint64 { return uint64(getg()) }
