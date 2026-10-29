// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package wasm

// LibcModule identifies imports that switch from a Go goroutine stack to the
// calling thread's C stack for the duration of the call.
const LibcModule = "libc"

const (
	// WasixMainExport is the libc CRT entry into the Go runtime.
	WasixMainExport = "__main_argc_argv"
	// WasixThreadStartExport is the pthread entry into the Go runtime.
	WasixThreadStartExport = "goMStart"
	// WasixCgoCallbackExport is the libc entry for callbacks from C.
	WasixCgoCallbackExport = "crosscall2"
	// WasixSignalExport is the libc signal-handler entry into the runtime.
	WasixSignalExport = "goSignalHandler"
)
