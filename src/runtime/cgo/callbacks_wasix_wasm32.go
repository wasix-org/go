// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cgo

import "unsafe"

//go:linkname runtimeCgocallback runtime.wasmCgocallback
func runtimeCgocallback(fn, frame unsafe.Pointer, ctxt uintptr)

//go:linkname runtimeCgoTopofstack runtime.cgoTopofstack
func runtimeCgoTopofstack() uintptr

//go:wasmexport _cgo_topofstack
//go:nosplit
func wasmCgoTopofstack() uintptr {
	return runtimeCgoTopofstack()
}

//go:wasmexport crosscall2
//go:nosplit
func wasmCrosscall2(fn, frame unsafe.Pointer, _ int32, ctxt uintptr) {
	runtimeCgocallback(fn, frame, ctxt)
}
