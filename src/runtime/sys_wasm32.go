// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm32

package runtime

import (
	"internal/abi"
	"internal/runtime/sys"
	"unsafe"
)

type m0Stack struct {
	_ [8192 * sys.StackGuardMultiplier]byte
}

var wasmStack m0Stack

// The linker replaces these symbols with the synthetic-PC resume map and its
// entry count. Entry zero is reserved as an invalid PC.
var wasmResumeTable [1]uint64
var wasmResumeTableLen uint32

const (
	wasmResumeEntrySize   = abi.WasmResumeEntrySize
	wasmResumeBlockOffset = abi.WasmResumeBlockOffset
	wasmResumeTableOffset = abi.WasmResumeTableOffset
)

func wasmPCToTableSlot(pc uintptr) (uintptr, bool) {
	if !wasmResumePCInRange(pc, wasmResumeTableLen) {
		return 0, false
	}
	p := unsafe.Add(unsafe.Pointer(&wasmResumeTable[0]), pc*wasmResumeEntrySize+wasmResumeTableOffset)
	slot := *(*uint32)(p)
	return uintptr(slot), slot != 0
}

func wasmTableSlotToPC(slot uintptr) (uintptr, bool) {
	table := unsafe.Slice(&wasmResumeTable[0], wasmResumeTableLen)
	return wasmTableSlotToPCIn(table, slot)
}

func wasmTableSlotToPCIn(table []uint64, slot uintptr) (uintptr, bool) {
	for pc, entry := range table {
		if uint32(entry) == 0 && uint32(entry>>32) == uint32(slot) {
			return uintptr(pc), pc != 0
		}
	}
	return 0, false
}

func wasmResumePCInRange(pc uintptr, tableLen uint32) bool {
	return pc != 0 && pc < uintptr(tableLen)
}

func wasmDiv()
func wasmTruncS()
func wasmTruncU()

func gostartcall(buf *gobuf, fn, ctxt unsafe.Pointer) {
	sp := buf.sp
	sp -= 8
	*(*uint64)(unsafe.Pointer(sp)) = uint64(buf.pc)
	buf.sp = sp
	buf.pc = uintptr(fn)
	buf.ctxt = ctxt
}

func notInitialized()

//go:nosplit
func notInitialized1() {
	writeErrStr("runtime: wasmexport function called before runtime initialization\n")
	exit(1)
}
