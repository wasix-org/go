// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm32

package runtime_test

import (
	"runtime"
	"testing"
)

func TestWasmResumePCInRange(t *testing.T) {
	const tableLen = 3
	for _, test := range []struct {
		name string
		pc   uintptr
		want bool
	}{
		{name: "zero", pc: 0, want: false},
		{name: "first entry", pc: 1, want: true},
		{name: "last entry", pc: tableLen - 1, want: true},
		{name: "table length", pc: tableLen, want: false},
		{name: "past table", pc: tableLen + 1, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := runtime.WasmResumePCInRangeForTest(test.pc, tableLen); got != test.want {
				t.Errorf("wasmResumePCInRange(%d, %d) = %v, want %v", test.pc, tableLen, got, test.want)
			}
		})
	}
}

func TestWasmTableSlotToPC(t *testing.T) {
	table := []uint64{
		0,
		uint64(19)<<32 | 1,
		uint64(19) << 32,
		uint64(27) << 32,
	}
	if pc, ok := runtime.WasmTableSlotToPCInForTest(table, 19); !ok || pc != 2 {
		t.Fatalf("wasmTableSlotToPCIn(table, 19) = (%d, %v), want (2, true)", pc, ok)
	}
	if pc, ok := runtime.WasmTableSlotToPCInForTest(table, 99); ok || pc != 0 {
		t.Fatalf("wasmTableSlotToPCIn(table, 99) = (%d, %v), want (0, false)", pc, ok)
	}
}
