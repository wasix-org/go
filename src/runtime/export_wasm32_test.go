// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm32

package runtime

func WasmResumePCInRangeForTest(pc uintptr, tableLen uint32) bool {
	return wasmResumePCInRange(pc, tableLen)
}

func WasmTableSlotToPCInForTest(table []uint64, slot uintptr) (uintptr, bool) {
	return wasmTableSlotToPCIn(table, slot)
}
