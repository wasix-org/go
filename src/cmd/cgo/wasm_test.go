// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestWasmObjectDataAndRelocations(t *testing.T) {
	data := wasmTestSection(wasmSectionData, []byte{
		1,        // segment count
		0,        // active segment, implicit memory
		0x41, 16, // i32.const 16
		0x0b, // end
		4, 1, 2, 3, 4,
	})
	info := make([]byte, 16)
	debugInfo := wasmTestCustomSection(".debug_info", info)

	symbols := []byte{
		4, // symbol count
		wasmSymbolData, 0, 1, 'x', 0, 1, 2,
		wasmSymbolSection, 0, 1,
		0, 0, 0, 1, 'f', // defined function symbol
		2, wasmSymbolUndefined, 0, // global symbol whose name comes from its import
	}
	linking := append([]byte{2, 8, byte(len(symbols))}, symbols...)
	reloc := []byte{
		1, // .debug_info section index
		4, // relocation count
		wasmRelocMemoryAddrI32, 0, 0, 3,
		wasmRelocSectionOffsetI32, 4, 1, 7,
		wasmRelocFunctionOffsetI32, 8, 2, 3,
		wasmRelocGlobalIndexI32, 12, 3,
	}

	object := append([]byte("\x00asm\x01\x00\x00\x00"), data...)
	object = append(object, debugInfo...)
	object = append(object, wasmTestCustomSection("linking", linking)...)
	object = append(object, wasmTestCustomSection("reloc..debug_info", reloc)...)
	path := filepath.Join(t.TempDir(), "test.o")
	if err := os.WriteFile(path, object, 0o600); err != nil {
		t.Fatal(err)
	}

	f, err := openWasmObject(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.symbolData()["x"]; string(got) != "\x02\x03" {
		t.Fatalf("symbol x data = %v, want [2 3]", got)
	}
	if got := binary.LittleEndian.Uint32(f.custom[".debug_info"][:4]); got != 20 {
		t.Errorf("memory relocation = %d, want 20", got)
	}
	if got := binary.LittleEndian.Uint32(f.custom[".debug_info"][4:]); got != 7 {
		t.Errorf("section relocation = %d, want 7", got)
	}
	if got := binary.LittleEndian.Uint64(f.custom[".debug_info"][8:]); got != 0 {
		t.Errorf("unused relocations changed type-inference data: %#x", got)
	}
}

func wasmTestCustomSection(name string, payload []byte) []byte {
	b := append([]byte{byte(len(name))}, name...)
	b = append(b, payload...)
	return wasmTestSection(wasmSectionCustom, b)
}

func wasmTestSection(id byte, payload []byte) []byte {
	return append([]byte{id, byte(len(payload))}, payload...)
}
