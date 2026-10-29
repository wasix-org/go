// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"debug/dwarf"
	"encoding/binary"
	"fmt"
	"os"
)

const (
	wasmSectionCustom = 0
	wasmSectionData   = 11

	wasmSymbolData    = 1
	wasmSymbolSection = 3

	wasmSymbolUndefined    = 0x10
	wasmSymbolExplicitName = 0x40

	wasmRelocMemoryAddrLEB       = 3
	wasmRelocMemoryAddrSLEB      = 4
	wasmRelocMemoryAddrI32       = 5
	wasmRelocFunctionOffsetI32   = 8
	wasmRelocSectionOffsetI32    = 9
	wasmRelocMemoryAddrRelSLEB   = 11
	wasmRelocTableIndexRelSLEB   = 12
	wasmRelocGlobalIndexI32      = 13
	wasmRelocMemoryAddrLEB64     = 14
	wasmRelocMemoryAddrSLEB64    = 15
	wasmRelocMemoryAddrI64       = 16
	wasmRelocMemoryAddrRelSLEB64 = 17
	wasmRelocFunctionOffsetI64   = 23
	wasmRelocMemoryAddrLocrelI32 = 24
)

type wasmSection struct {
	name string
	data []byte
}

type wasmDataSegment struct {
	addr uint32
	data []byte
}

type wasmSymbol struct {
	kind    uint8
	name    string
	segment uint64
	offset  uint64
	size    uint64
}

type wasmObject struct {
	sections []wasmSection
	custom   map[string][]byte
	segments []wasmDataSegment
	symbols  []wasmSymbol
}

type wasmReader struct {
	b   []byte
	off int
}

func openWasmObject(name string) (*wasmObject, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	if len(b) < 8 || string(b[:4]) != "\x00asm" || binary.LittleEndian.Uint32(b[4:8]) != 1 {
		return nil, fmt.Errorf("not a WebAssembly object")
	}

	o := &wasmObject{custom: make(map[string][]byte)}
	r := wasmReader{b: b[8:]}
	for r.off < len(r.b) {
		id, err := r.byte()
		if err != nil {
			return nil, err
		}
		n, err := r.uleb()
		if err != nil {
			return nil, err
		}
		payload, err := r.bytes(n)
		if err != nil {
			return nil, err
		}
		section := wasmSection{data: payload}
		if id == wasmSectionCustom {
			cr := wasmReader{b: payload}
			section.name, err = cr.name()
			if err != nil {
				return nil, err
			}
			section.data = append([]byte(nil), cr.b[cr.off:]...)
			o.custom[section.name] = section.data
		}
		o.sections = append(o.sections, section)
		if id == wasmSectionData {
			if err := o.readData(payload); err != nil {
				return nil, err
			}
		}
	}

	if linking := o.custom["linking"]; linking != nil {
		if err := o.readLinking(linking); err != nil {
			return nil, fmt.Errorf("linking section: %w", err)
		}
	}
	if err := o.applyDebugInfoRelocations(); err != nil {
		return nil, fmt.Errorf(".debug_info relocations: %w", err)
	}
	return o, nil
}

func (o *wasmObject) DWARF() (*dwarf.Data, error) {
	return dwarf.New(
		o.custom[".debug_abbrev"],
		o.custom[".debug_aranges"],
		o.custom[".debug_frame"],
		o.custom[".debug_info"],
		o.custom[".debug_line"],
		o.custom[".debug_pubnames"],
		o.custom[".debug_ranges"],
		o.custom[".debug_str"],
	)
}

func (o *wasmObject) symbolData() map[string][]byte {
	data := make(map[string][]byte)
	for _, sym := range o.symbols {
		if sym.kind != wasmSymbolData || sym.name == "" || sym.segment >= uint64(len(o.segments)) {
			continue
		}
		seg := o.segments[sym.segment].data
		if sym.offset > uint64(len(seg)) || sym.size > uint64(len(seg))-sym.offset {
			continue
		}
		data[sym.name] = seg[sym.offset : sym.offset+sym.size]
	}
	return data
}

func (o *wasmObject) readData(payload []byte) error {
	r := wasmReader{b: payload}
	n, err := r.uleb()
	if err != nil {
		return err
	}
	for range n {
		flags, err := r.uleb()
		if err != nil {
			return err
		}
		var addr int64
		switch flags {
		case 0:
			addr, err = r.constExpr()
		case 1:
			// Passive segments have no memory address.
		case 2:
			if _, err = r.uleb(); err == nil {
				addr, err = r.constExpr()
			}
		default:
			return fmt.Errorf("unsupported WebAssembly data segment flags %#x", flags)
		}
		if err != nil {
			return err
		}
		sz, err := r.uleb()
		if err != nil {
			return err
		}
		b, err := r.bytes(sz)
		if err != nil {
			return err
		}
		o.segments = append(o.segments, wasmDataSegment{addr: uint32(addr), data: b})
	}
	return nil
}

func (o *wasmObject) readLinking(payload []byte) error {
	r := wasmReader{b: payload}
	version, err := r.uleb()
	if err != nil {
		return err
	}
	if version != 2 {
		return fmt.Errorf("unsupported WebAssembly linking metadata version %d", version)
	}
	for r.off < len(r.b) {
		id, err := r.byte()
		if err != nil {
			return err
		}
		n, err := r.uleb()
		if err != nil {
			return err
		}
		b, err := r.bytes(n)
		if err != nil {
			return err
		}
		if id == 8 {
			if err := o.readSymbolTable(b); err != nil {
				return err
			}
		}
	}
	return nil
}

func (o *wasmObject) readSymbolTable(payload []byte) error {
	r := wasmReader{b: payload}
	n, err := r.uleb()
	if err != nil {
		return err
	}
	for i := uint64(0); i < n; i++ {
		kind, err := r.byte()
		if err != nil {
			return err
		}
		flags, err := r.uleb()
		if err != nil {
			return fmt.Errorf("symbol %d (kind %d, flags %#x): %w", i, kind, flags, err)
		}
		sym := wasmSymbol{kind: kind}
		switch kind {
		case wasmSymbolData:
			sym.name, err = r.name()
			if err == nil && flags&wasmSymbolUndefined == 0 {
				sym.segment, err = r.uleb()
			}
			if err == nil && flags&wasmSymbolUndefined == 0 {
				sym.offset, err = r.uleb()
			}
			if err == nil && flags&wasmSymbolUndefined == 0 {
				sym.size, err = r.uleb()
			}
		case wasmSymbolSection:
			sym.segment, err = r.uleb()
		default:
			_, err = r.uleb()
			if err == nil && (flags&wasmSymbolUndefined == 0 || flags&wasmSymbolExplicitName != 0) {
				sym.name, err = r.name()
			}
		}
		if err != nil {
			return fmt.Errorf("symbol %d (kind %d, flags %#x): %w", i, kind, flags, err)
		}
		o.symbols = append(o.symbols, sym)
	}
	return nil
}

func (o *wasmObject) applyDebugInfoRelocations() error {
	payload := o.custom["reloc..debug_info"]
	if payload == nil {
		return nil
	}
	r := wasmReader{b: payload}
	section, err := r.uleb()
	if err != nil {
		return err
	}
	if section >= uint64(len(o.sections)) || o.sections[section].name != ".debug_info" {
		return fmt.Errorf("WebAssembly .debug_info relocation names section %d", section)
	}
	n, err := r.uleb()
	if err != nil {
		return err
	}
	info := o.custom[".debug_info"]
	for range n {
		typ, err := r.uleb()
		if err != nil {
			return err
		}
		off, err := r.uleb()
		if err != nil {
			return err
		}
		symIndex, err := r.uleb()
		if err != nil {
			return err
		}
		if symIndex >= uint64(len(o.symbols)) {
			return fmt.Errorf("WebAssembly relocation references symbol %d", symIndex)
		}
		var addend int64
		if wasmRelocHasAddend(typ) {
			addend, err = r.sleb()
			if err != nil {
				return err
			}
		}
		if off > uint64(len(info)) || uint64(len(info))-off < 4 {
			return fmt.Errorf("WebAssembly relocation offset %#x is outside .debug_info", off)
		}
		sym := o.symbols[symIndex]
		var value int64
		switch typ {
		case wasmRelocMemoryAddrI32:
			if sym.kind != wasmSymbolData || sym.segment >= uint64(len(o.segments)) {
				return fmt.Errorf("WebAssembly memory relocation references non-data symbol %d", symIndex)
			}
			value = int64(o.segments[sym.segment].addr) + int64(sym.offset) + addend
		case wasmRelocSectionOffsetI32:
			if sym.kind != wasmSymbolSection {
				return fmt.Errorf("WebAssembly section relocation references non-section symbol %d", symIndex)
			}
			value = addend
		case wasmRelocFunctionOffsetI32, wasmRelocGlobalIndexI32:
			// Type inference does not use code or imported-global addresses.
		default:
			return fmt.Errorf("unsupported WebAssembly .debug_info relocation %d", typ)
		}
		binary.LittleEndian.PutUint32(info[off:off+4], uint32(value))
	}
	return nil
}

func wasmRelocHasAddend(typ uint64) bool {
	switch typ {
	case wasmRelocMemoryAddrLEB,
		wasmRelocMemoryAddrSLEB,
		wasmRelocMemoryAddrI32,
		wasmRelocFunctionOffsetI32,
		wasmRelocSectionOffsetI32,
		wasmRelocMemoryAddrRelSLEB,
		wasmRelocTableIndexRelSLEB,
		wasmRelocMemoryAddrLEB64,
		wasmRelocMemoryAddrSLEB64,
		wasmRelocMemoryAddrI64,
		wasmRelocMemoryAddrRelSLEB64,
		wasmRelocFunctionOffsetI64,
		wasmRelocMemoryAddrLocrelI32:
		return true
	}
	return false
}

func (r *wasmReader) byte() (byte, error) {
	if r.off >= len(r.b) {
		return 0, fmt.Errorf("truncated WebAssembly object")
	}
	b := r.b[r.off]
	r.off++
	return b, nil
}

func (r *wasmReader) bytes(n uint64) ([]byte, error) {
	if n > uint64(len(r.b)-r.off) {
		return nil, fmt.Errorf("truncated WebAssembly object")
	}
	b := r.b[r.off : r.off+int(n)]
	r.off += int(n)
	return b, nil
}

func (r *wasmReader) name() (string, error) {
	n, err := r.uleb()
	if err != nil {
		return "", err
	}
	b, err := r.bytes(n)
	return string(b), err
}

func (r *wasmReader) uleb() (uint64, error) {
	var value uint64
	for shift := uint(0); shift < 64; shift += 7 {
		b, err := r.byte()
		if err != nil {
			return 0, err
		}
		value |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return value, nil
		}
	}
	return 0, fmt.Errorf("invalid WebAssembly unsigned LEB128")
}

func (r *wasmReader) sleb() (int64, error) {
	var value uint64
	var b byte
	var shift uint
	for ; shift < 64; shift += 7 {
		var err error
		b, err = r.byte()
		if err != nil {
			return 0, err
		}
		value |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			shift += 7
			if shift < 64 && b&0x40 != 0 {
				value |= ^uint64(0) << shift
			}
			return int64(value), nil
		}
	}
	return 0, fmt.Errorf("invalid WebAssembly signed LEB128")
}

func (r *wasmReader) constExpr() (int64, error) {
	op, err := r.byte()
	if err != nil {
		return 0, err
	}
	if op != 0x41 {
		return 0, fmt.Errorf("unsupported WebAssembly data segment initializer opcode %#x", op)
	}
	value, err := r.sleb()
	if err != nil {
		return 0, err
	}
	end, err := r.byte()
	if err != nil {
		return 0, err
	}
	if end != 0x0b {
		return 0, fmt.Errorf("unterminated WebAssembly data segment initializer")
	}
	return value, nil
}
