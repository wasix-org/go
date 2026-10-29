// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package wasm

import (
	"bytes"
	"cmd/internal/obj"
	"encoding/binary"
	"internal/abi"
	"testing"
)

func TestSyntheticPCSpacingPreservesFindFuncCapacity(t *testing.T) {
	pc, next, ok := wasm32SyntheticPCRange(70_000, 3)
	if !ok || pc != 70_001 || next != 70_016 {
		t.Fatalf("wasm32SyntheticPCRange(70000, 3) = (%d, %d, %v)", pc, next, ok)
	}

	va := uint64(0)
	for range 257 {
		pc, va, ok = wasm32SyntheticPCRange(va, 1)
		if !ok {
			t.Fatal("synthetic PC space exhausted")
		}
	}
	if pc <= abi.FuncTabBucketSize {
		t.Fatalf("257th single-resume function PC = %d; want beyond one findfunc bucket", pc)
	}
}

func TestDenseResumeEntry(t *testing.T) {
	entry := make([]byte, abi.WasmResumeEntrySize)
	putResumeEntry(entry, 2, 70_000)
	if got := binary.LittleEndian.Uint32(entry[abi.WasmResumeBlockOffset:]); got != 2 {
		t.Fatalf("resume block = %d, want 2", got)
	}
	if got := binary.LittleEndian.Uint32(entry[abi.WasmResumeTableOffset:]); got != 70_000 {
		t.Fatalf("table slot = %d, want 70000", got)
	}
	if wasmRelocTableIndexI32 != 2 {
		t.Fatalf("table slot relocation = %d, want R_WASM_TABLE_INDEX_I32", wasmRelocTableIndexI32)
	}
}

func TestExternalFieldsToTypes(t *testing.T) {
	fields := []obj.WasmField{
		{Type: obj.WasmGoStackPointer},
		{Type: obj.WasmI32},
		{Type: obj.WasmPtr},
		{Type: obj.WasmI64},
	}
	if got, want := externalFieldsToTypes(fields), []byte{I32, I32, I64}; !bytes.Equal(got, want) {
		t.Fatalf("externalFieldsToTypes() = %x, want %x", got, want)
	}
}

func TestExternalDataRangeIncludesTextSegmentRodata(t *testing.T) {
	first, last := int64(-1), int64(0)
	for _, symbol := range []struct {
		value int64
		size  int64
	}{{0xc740, 16}, {0xe8000, 32}} {
		first, last = includeExternalDataRange(first, last, symbol.value, symbol.size)
	}
	if first != 0xc740 || last != 0xe8020 {
		t.Fatalf("data range = [%#x, %#x), want [0xc740, 0xe8020)", first, last)
	}
}

func TestExternalObjectSectionOrderAndRelocationTargets(t *testing.T) {
	o := &wasmExternalObject{
		types: []*wasmFuncType{{Params: []byte{I32}, Results: []byte{I32}}},
		funcs: []wasmExternalFunc{{
			typeIndex: 0,
			body:      []byte{0, 0x0b},
			relocs:    []wasmObjectReloc{{typ: wasmRelocGlobalIndexLEB, symbol: 0}},
		}},
		data:       []byte{0},
		dataRelocs: []wasmObjectReloc{{typ: wasmRelocTableIndexI32, symbol: 70_000}},
	}
	binary := o.encode()
	if len(binary) < 8 || !bytes.Equal(binary[:8], []byte("\x00asm\x01\x00\x00\x00")) {
		t.Fatalf("bad WebAssembly header: %x", binary)
	}

	type section struct {
		id      byte
		name    string
		payload []byte
	}
	var sections []section
	for p := binary[8:]; len(p) != 0; {
		id := p[0]
		size, n := readUleb(p[1:])
		if n == 0 || int(size) > len(p)-1-n {
			t.Fatalf("malformed section at offset %d", len(binary)-len(p))
		}
		payload := p[1+n : 1+n+int(size)]
		s := section{id: id, payload: payload}
		if id == sectionCustom {
			nameLen, nameBytes := readUleb(payload)
			if nameBytes == 0 || int(nameLen) > len(payload)-nameBytes {
				t.Fatalf("malformed custom section name")
			}
			s.name = string(payload[nameBytes : nameBytes+int(nameLen)])
		}
		sections = append(sections, s)
		p = p[1+n+int(size):]
	}

	wantIDs := []byte{sectionType, sectionImport, sectionFunction, sectionGlobal, sectionElement, 12, sectionCode, sectionData}
	for i, want := range wantIDs {
		if sections[i].id != want {
			t.Fatalf("section %d has id %d, want %d", i, sections[i].id, want)
		}
	}
	foundCodeReloc := false
	foundDataReloc := false
	for _, s := range sections {
		if s.name != "reloc.CODE" && s.name != "reloc.DATA" {
			continue
		}
		nameLen, n := readUleb(s.payload)
		p := s.payload[n+int(nameLen):]
		target, n := readUleb(p)
		p = p[n:]
		if s.name == "reloc.CODE" {
			if target != 6 {
				t.Fatalf("reloc.CODE targets section %d, want code section index 6", target)
			}
			foundCodeReloc = true
			continue
		}
		if target != 7 {
			t.Fatalf("reloc.DATA targets section %d, want data section index 7", target)
		}
		count, n := readUleb(p)
		p = p[n:]
		typ, n := readUleb(p)
		p = p[n:]
		_, n = readUleb(p)
		p = p[n:]
		symbol, n := readUleb(p)
		p = p[n:]
		if count != 1 || typ != wasmRelocTableIndexI32 || symbol != 70_000 || len(p) != 0 {
			t.Fatalf("reloc.DATA = count %d, type %d, symbol %d, trailing %x", count, typ, symbol, p)
		}
		foundDataReloc = true
	}
	if !foundCodeReloc || !foundDataReloc {
		t.Fatalf("relocation sections found: code=%v data=%v", foundCodeReloc, foundDataReloc)
	}
}

func TestUndefinedDataSymbolEncoding(t *testing.T) {
	var got bytes.Buffer
	writeLinkingSymbol(&got, wasmObjectSymbol{kind: wasmSymData, flags: wasmSymUndefined, name: "data"})
	want := []byte{wasmSymData, wasmSymUndefined, 4, 'd', 'a', 't', 'a'}
	if !bytes.Equal(got.Bytes(), want) {
		t.Fatalf("undefined data symbol = %x, want %x", got.Bytes(), want)
	}
}

func TestFixedLengthSLEB(t *testing.T) {
	for _, test := range []struct {
		value  int64
		length int
		want   []byte
	}{
		{0, 5, []byte{0x80, 0x80, 0x80, 0x80, 0}},
		{-1, 5, []byte{0xff, 0xff, 0xff, 0xff, 0x7f}},
	} {
		var b bytes.Buffer
		writeSleb128FixedLength(&b, test.value, test.length)
		if !bytes.Equal(b.Bytes(), test.want) {
			t.Errorf("writeSleb128FixedLength(%d, %d) = %x, want %x", test.value, test.length, b.Bytes(), test.want)
		}
	}
}

func TestRelocationSectionSortsOffsets(t *testing.T) {
	b := relocationSection("reloc.DATA", 7, []wasmObjectReloc{
		{typ: wasmRelocTableIndexI32, offset: 9, symbol: 1},
		{typ: wasmRelocTableIndexI32, offset: 2, symbol: 2},
	})
	nameLen, n := readUleb(b)
	p := b[n+int(nameLen):]
	_, n = readUleb(p)
	p = p[n:]
	_, n = readUleb(p)
	p = p[n:]
	_, n = readUleb(p)
	p = p[n:]
	firstOffset, _ := readUleb(p)
	if firstOffset != 2 {
		t.Fatalf("first relocation offset = %d, want 2", firstOffset)
	}
}

func TestWasmAddressRelocation(t *testing.T) {
	for _, test := range []struct {
		opcode byte
		length int
		typ    uint32
	}{
		{0x41, 5, wasmRelocMemoryAddrSLEB},
		{0x42, 10, wasmRelocMemoryAddrSLEB64},
	} {
		length, typ := wasmAddressRelocation([]byte{test.opcode}, 1)
		if length != test.length || typ != test.typ {
			t.Errorf("wasmAddressRelocation(%#x) = (%d, %d), want (%d, %d)", test.opcode, length, typ, test.length, test.typ)
		}
	}
}
