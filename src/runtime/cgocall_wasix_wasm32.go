// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package runtime

import "unsafe"

//go:nosplit
//go:linkname cgoTopofstack
func cgoTopofstack() uintptr {
	return getg().m.curg.stack.hi
}

//go:nosplit
//go:linkname wasmCgocallback
func wasmCgocallback(fn, frame unsafe.Pointer, ctxt uintptr) {
	gp := getg()
	pc, ok := wasmTableSlotToPC(uintptr(fn))
	if !ok {
		throw("cgo callback has invalid function pointer")
	}
	if gp == nil {
		needm(false)
		wasmCgocallbackForeign(unsafe.Pointer(pc), frame, ctxt)
		dropm()
		return
	}
	if gp.m == nil || gp != gp.m.curg {
		throw("cgo callback on invalid g")
	}
	cgocallbackg(unsafe.Pointer(pc), frame, ctxt)
}

func wasmCgocallbackForeign(fn, frame unsafe.Pointer, ctxt uintptr)
