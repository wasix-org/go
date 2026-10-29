// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package wasm

import (
	"bytes"
	"cmd/internal/obj"
	"cmd/internal/objabi"
	"cmd/link/internal/ld"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"cmp"
	"encoding/binary"
	"fmt"
	"internal/abi"
	"slices"
)

const (
	wasmRelocFunctionIndexLEB = 0
	wasmRelocTableIndexI32    = 2
	wasmRelocMemoryAddrSLEB   = 4
	wasmRelocMemoryAddrI32    = 5
	wasmRelocTypeIndexLEB     = 6
	wasmRelocGlobalIndexLEB   = 7
	wasmRelocMemoryAddrSLEB64 = 15
	wasmRelocMemoryAddrI64    = 16
	wasmRelocTableNumberLEB   = 20

	wasmSymFunction = 0
	wasmSymData     = 1
	wasmSymGlobal   = 2
	wasmSymTable    = 5

	wasmSymBindingLocal = 0x2
	wasmSymUndefined    = 0x10
	wasmSymExported     = 0x20
	wasmSymNoStrip      = 0x80

	wasmSegmentRetain = 0x4
)

type wasmObjectReloc struct {
	typ    uint32
	offset uint32
	symbol uint32
	addend int64
}

type wasmObjectSymbol struct {
	kind       byte
	flags      uint32
	index      uint32
	name       string
	dataOffset uint32
	dataSize   uint32
}

type wasmExternalFunc struct {
	sym       loader.Sym
	typeIndex uint32
	body      []byte
	relocs    []wasmObjectReloc
}

type wasmExternalImport struct {
	name      string
	typeIndex uint32
	fnIndex   uint32
	symbol    uint32
}

type wasmExternalObject struct {
	ctxt *ld.Link
	ldr  *loader.Loader

	types   []*wasmFuncType
	funcs   []wasmExternalFunc
	imports []wasmExternalImport
	symbols []wasmObjectSymbol

	funcSymbols   map[loader.Sym]uint32
	dataSymbols   map[loader.Sym]uint32
	globalSymbols [9]uint32
	tableSymbol   uint32
	exported      map[loader.Sym]bool

	dataBase   int64
	data       []byte
	dataRelocs []wasmObjectReloc
}

func writeExternalObject(ctxt *ld.Link, ldr *loader.Loader) {
	o := &wasmExternalObject{
		ctxt:        ctxt,
		ldr:         ldr,
		types:       []*wasmFuncType{{Params: []byte{I32}, Results: []byte{I32}}},
		funcSymbols: make(map[loader.Sym]uint32),
		dataSymbols: make(map[loader.Sym]uint32),
		exported:    make(map[loader.Sym]bool),
	}
	for _, s := range ldr.WasmExports {
		o.exported[s] = true
	}
	o.collectFunctions()
	o.collectCgoFunctionImports()
	o.collectData()
	o.collectSymbols()
	o.addResumeTableRelocations()
	o.rewriteFunctions()
	o.rewriteDataRelocations()
	ctxt.Out.Write(o.encode())
}

func (o *wasmExternalObject) collectCgoFunctionImports() {
	seen := make(map[loader.Sym]bool)
	for _, s := range o.ctxt.DataSymbols() {
		relocs := o.ldr.Relocs(s)
		for i := 0; i < relocs.Count(); i++ {
			r := relocs.At(i)
			if r.Type() != objabi.R_ADDR || !o.ctxt.IsWasmCgoFunctionImport(r.Sym()) || seen[r.Sym()] {
				continue
			}
			seen[r.Sym()] = true
			o.imports = append(o.imports, wasmExternalImport{name: o.ldr.SymName(r.Sym()), typeIndex: 0})
		}
	}
	for i := range o.imports {
		o.imports[i].fnIndex = uint32(i)
	}
}

func (o *wasmExternalObject) addResumeTableRelocations() {
	table := o.ldr.Lookup(wasmResumeTableName, 0)
	if table == 0 {
		return
	}
	tableOffset := o.ldr.SymValue(table) - o.dataBase
	for _, fn := range o.funcs {
		pc := uint64(o.ldr.SymValue(fn.sym))
		count := wasm32ResumeCount(o.ldr, fn.sym)
		for block := uint64(0); block < count; block++ {
			off := tableOffset + int64((pc+block)*abi.WasmResumeEntrySize)
			if off < 0 || off+abi.WasmResumeEntrySize > int64(len(o.data)) {
				o.ldr.Errorf(fn.sym, "WebAssembly resume entry is outside %s", wasmResumeTableName)
				break
			}
			putResumeEntry(o.data[off:], uint32(block), 0)
			o.dataRelocs = append(o.dataRelocs, wasmObjectReloc{
				typ: wasmRelocTableIndexI32, offset: uint32(off + abi.WasmResumeTableOffset),
				symbol: o.funcSymbols[fn.sym],
			})
		}
	}
}

func putResumeEntry(entry []byte, block, tableSlot uint32) {
	binary.LittleEndian.PutUint32(entry[abi.WasmResumeBlockOffset:], block)
	binary.LittleEndian.PutUint32(entry[abi.WasmResumeTableOffset:], tableSlot)
}

func (o *wasmExternalObject) collectFunctions() {
	importsByName := make(map[string]int)
	for _, fn := range o.ctxt.Textp {
		typ := o.functionType(fn)
		o.funcs = append(o.funcs, wasmExternalFunc{sym: fn, typeIndex: typ})
		relocs := o.ldr.Relocs(fn)
		for i := 0; i < relocs.Count(); i++ {
			if relocs.At(i).Type() != objabi.R_WASMIMPORT {
				continue
			}
			wsym := o.ldr.WasmImportSym(fn)
			if wsym == 0 {
				o.ldr.Errorf(fn, "missing WebAssembly import metadata")
				continue
			}
			wi := readWasmImport(o.ldr, wsym)
			importType := lookupType(&wasmFuncType{
				Params:  externalFieldsToTypes(wi.Params),
				Results: externalFieldsToTypes(wi.Results),
			}, &o.types)
			key := fmt.Sprintf("%s\x00%d", wi.Name, importType)
			if n, ok := importsByName[key]; ok {
				if o.imports[n].name != wi.Name {
					panic("inconsistent WebAssembly import key")
				}
				continue
			}
			importsByName[key] = len(o.imports)
			o.imports = append(o.imports, wasmExternalImport{name: wi.Name, typeIndex: importType})
		}
	}
	for i := range o.imports {
		o.imports[i].fnIndex = uint32(i)
	}
}

func (o *wasmExternalObject) functionType(fn loader.Sym) uint32 {
	typ := uint32(0)
	if sig, ok := wasmFuncTypes[o.ldr.SymName(fn)]; ok {
		typ = lookupType(sig, &o.types)
	}
	if s := o.ldr.WasmTypeSym(fn); s != 0 {
		var wt obj.WasmFuncType
		wt.Read(o.ldr.Data(s))
		typ = lookupType(&wasmFuncType{
			Params:  externalFieldsToTypes(wt.Params),
			Results: externalFieldsToTypes(wt.Results),
		}, &o.types)
	}
	return typ
}

func externalFieldsToTypes(fields []obj.WasmField) []byte {
	types := make([]byte, 0, len(fields))
	for _, f := range fields {
		if f.Type == obj.WasmGoStackPointer {
			continue
		}
		switch f.Type {
		case obj.WasmI32, obj.WasmPtr, obj.WasmBool:
			types = append(types, I32)
		case obj.WasmI64:
			types = append(types, I64)
		case obj.WasmF32:
			types = append(types, F32)
		case obj.WasmF64:
			types = append(types, F64)
		case obj.WasmV128:
			types = append(types, V128)
		default:
			panic(fmt.Sprintf("externalFieldsToTypes: unknown field type %d", f.Type))
		}
	}
	return types
}

func (o *wasmExternalObject) collectData() {
	first, last := int64(-1), int64(0)
	for _, s := range o.ctxt.DataSymbols() {
		first, last = includeExternalDataRange(first, last, o.ldr.SymValue(s), o.ldr.SymSize(s))
	}
	if first < 0 {
		first = 0
	}
	o.dataBase = first
	oldMode := o.ctxt.LinkMode
	o.ctxt.LinkMode = ld.LinkInternal
	o.data = ld.DatblkBytes(o.ctxt, first, last-first)
	o.ctxt.LinkMode = oldMode
}

func includeExternalDataRange(first, last, start, size int64) (int64, int64) {
	if first < 0 || start < first {
		first = start
	}
	if end := start + size; end > last {
		last = end
	}
	return first, last
}

func (o *wasmExternalObject) collectSymbols() {
	for i, fn := range o.funcs {
		flags := uint32(wasmSymBindingLocal | wasmSymNoStrip)
		name := o.ldr.SymName(fn.sym)
		if o.exported[fn.sym] {
			flags = wasmSymExported | wasmSymNoStrip
		} else if o.ldr.AttrCgoExportStatic(fn.sym) {
			flags = wasmSymNoStrip
			if extname := o.ldr.SymExtname(fn.sym); extname != "" {
				name = extname
			}
		}
		idx := uint32(len(o.symbols))
		o.funcSymbols[fn.sym] = idx
		o.symbols = append(o.symbols, wasmObjectSymbol{
			kind: wasmSymFunction, flags: flags,
			index: uint32(len(o.imports) + i), name: name,
		})
	}
	for i := range o.imports {
		idx := uint32(len(o.symbols))
		o.imports[i].symbol = idx
		o.symbols = append(o.symbols, wasmObjectSymbol{
			kind: wasmSymFunction, flags: wasmSymUndefined,
			index: o.imports[i].fnIndex, name: o.imports[i].name,
		})
	}
	globalNames := [...]string{
		"__go_wasm_sp", "__go_wasm_ctxt", "__go_wasm_g", "__go_wasm_ret0",
		"__go_wasm_ret1", "__go_wasm_ret2", "__go_wasm_ret3", "__go_wasm_pause",
	}
	for i, name := range globalNames {
		o.globalSymbols[i] = uint32(len(o.symbols))
		o.symbols = append(o.symbols, wasmObjectSymbol{
			kind: wasmSymGlobal, flags: wasmSymBindingLocal, index: uint32(i + 1), name: name,
		})
	}
	o.globalSymbols[8] = uint32(len(o.symbols))
	o.symbols = append(o.symbols, wasmObjectSymbol{
		kind: wasmSymGlobal, flags: wasmSymUndefined, index: 0, name: "__stack_pointer",
	})
	o.tableSymbol = uint32(len(o.symbols))
	o.symbols = append(o.symbols, wasmObjectSymbol{
		kind: wasmSymTable, flags: wasmSymUndefined | wasmSymNoStrip, index: 0, name: "__indirect_function_table",
	})
	for _, s := range o.ctxt.DataSymbols() {
		o.addDataSymbol(s)
	}
}

func (o *wasmExternalObject) addDataSymbol(s loader.Sym) uint32 {
	if idx, ok := o.dataSymbols[s]; ok {
		return idx
	}
	if o.ctxt.IsWasmCgoDataImport(s) {
		idx := uint32(len(o.symbols))
		o.dataSymbols[s] = idx
		o.symbols = append(o.symbols, wasmObjectSymbol{
			kind: wasmSymData, flags: wasmSymUndefined, name: o.ldr.SymName(s),
		})
		return idx
	}
	value := o.ldr.SymValue(s)
	if value < o.dataBase || value > o.dataBase+int64(len(o.data)) {
		o.ldr.Errorf(s, "data symbol at %#x is outside WebAssembly data segment [%#x, %#x)", value, o.dataBase, o.dataBase+int64(len(o.data)))
	}
	idx := uint32(len(o.symbols))
	o.dataSymbols[s] = idx
	o.symbols = append(o.symbols, wasmObjectSymbol{
		kind: wasmSymData, flags: wasmSymBindingLocal, name: o.ldr.SymName(s),
		dataOffset: uint32(value - o.dataBase), dataSize: uint32(o.ldr.SymSize(s)),
	})
	return idx
}

func (o *wasmExternalObject) rewriteFunctions() {
	for i := range o.funcs {
		fn := &o.funcs[i]
		if o.ldr.SymName(fn.sym) == "go:buildid" {
			fn.body = []byte{0, 0x41, 0, 0x0b}
			continue
		}
		p := o.ldr.Data(fn.sym)
		var out bytes.Buffer
		cursor := int32(0)
		relocs := o.ldr.Relocs(fn.sym)
		for ri := 0; ri < relocs.Count(); ri++ {
			r := relocs.At(ri)
			if r.Type() == objabi.R_WASMGLOBAL || r.Type() == objabi.R_WASMTYPE {
				out.Write(p[cursor:r.Off()])
				relocOffset := uint32(out.Len())
				writeUleb128FixedLength(&out, 0, 5)
				_, n := readUleb(p[r.Off():])
				cursor = r.Off() + int32(n)
				if r.Type() == objabi.R_WASMTYPE {
					if r.Add() < 0 || r.Add() >= int64(len(o.types)) {
						o.ldr.Errorf(fn.sym, "invalid WebAssembly function type %d", r.Add())
						continue
					}
					fn.relocs = append(fn.relocs, wasmObjectReloc{
						typ: wasmRelocTypeIndexLEB, offset: relocOffset, symbol: uint32(r.Add()),
					})
					_, n = readUleb(p[cursor:])
					if n == 0 {
						o.ldr.Errorf(fn.sym, "invalid WebAssembly call_indirect table index")
						continue
					}
					tableOffset := uint32(out.Len())
					writeUleb128FixedLength(&out, 0, 5)
					cursor += int32(n)
					fn.relocs = append(fn.relocs, wasmObjectReloc{
						typ: wasmRelocTableNumberLEB, offset: tableOffset, symbol: o.tableSymbol,
					})
					continue
				}
				if r.Add() < 0 || r.Add() >= int64(len(o.globalSymbols)) {
					o.ldr.Errorf(fn.sym, "invalid WebAssembly global register %d", r.Add())
					continue
				}
				fn.relocs = append(fn.relocs, wasmObjectReloc{
					typ: wasmRelocGlobalIndexLEB, offset: relocOffset,
					symbol: o.globalSymbols[r.Add()],
				})
				continue
			}
			if r.Siz() == 0 {
				continue
			}
			out.Write(p[cursor:r.Off()])
			cursor = r.Off()
			relocOffset := uint32(out.Len())
			switch r.Type() {
			case objabi.R_CALL:
				writeUleb128FixedLength(&out, 0, 5)
				target, ok := o.funcSymbols[r.Sym()]
				if !ok {
					o.ldr.Errorf(fn.sym, "call target %s has no WebAssembly symbol", o.ldr.SymName(r.Sym()))
				}
				fn.relocs = append(fn.relocs, wasmObjectReloc{typ: wasmRelocFunctionIndexLEB, offset: relocOffset, symbol: target})
			case objabi.R_WASMIMPORT:
				writeUleb128FixedLength(&out, 0, 5)
				imp := o.importForFunction(fn.sym)
				fn.relocs = append(fn.relocs, wasmObjectReloc{typ: wasmRelocFunctionIndexLEB, offset: relocOffset, symbol: imp.symbol})
			case objabi.R_ADDR:
				length, typ := wasmAddressRelocation(p, r.Off())
				if o.ldr.SymType(r.Sym()).IsText() {
					writeSleb128FixedLength(&out, o.ldr.SymValue(r.Sym())+r.Add(), length)
					break
				}
				writeSleb128FixedLength(&out, r.Add(), length)
				fn.relocs = append(fn.relocs, wasmObjectReloc{
					typ: typ, offset: relocOffset, symbol: o.addDataSymbol(r.Sym()), addend: r.Add(),
				})
			default:
				o.ldr.Errorf(fn.sym, "unsupported external WebAssembly relocation %s", sym.RelocName(o.ctxt.Arch, r.Type()))
			}
		}
		out.Write(p[cursor:])
		fn.body = out.Bytes()
	}
}

func wasmAddressRelocation(p []byte, off int32) (length int, typ uint32) {
	if off > 0 && p[off-1] == 0x41 {
		return 5, wasmRelocMemoryAddrSLEB
	}
	return 10, wasmRelocMemoryAddrSLEB64
}

func (o *wasmExternalObject) importForFunction(fn loader.Sym) wasmExternalImport {
	wsym := o.ldr.WasmImportSym(fn)
	if wsym == 0 {
		o.ldr.Errorf(fn, "missing WebAssembly import metadata")
		return wasmExternalImport{}
	}
	wi := readWasmImport(o.ldr, wsym)
	typ := lookupType(&wasmFuncType{Params: externalFieldsToTypes(wi.Params), Results: externalFieldsToTypes(wi.Results)}, &o.types)
	for _, imp := range o.imports {
		if imp.name == wi.Name && imp.typeIndex == typ {
			return imp
		}
	}
	o.ldr.Errorf(fn, "WebAssembly import %s has no object symbol", wi.Name)
	return wasmExternalImport{}
}

func (o *wasmExternalObject) rewriteDataRelocations() {
	for _, s := range o.ctxt.DataSymbols() {
		relocs := o.ldr.Relocs(s)
		for i := 0; i < relocs.Count(); i++ {
			r := relocs.At(i)
			if r.Type() != objabi.R_ADDR || o.ldr.SymType(r.Sym()).IsText() {
				continue
			}
			off := o.ldr.SymValue(s) - o.dataBase + int64(r.Off())
			if off < 0 || off+int64(r.Siz()) > int64(len(o.data)) {
				o.ldr.Errorf(s, "WebAssembly data relocation is outside the data segment")
				continue
			}
			switch r.Siz() {
			case 4:
				binary.LittleEndian.PutUint32(o.data[off:], uint32(r.Add()))
				if o.ctxt.IsWasmCgoFunctionImport(r.Sym()) {
					imp := o.cgoFunctionImport(r.Sym())
					o.dataRelocs = append(o.dataRelocs, wasmObjectReloc{
						typ: wasmRelocTableIndexI32, offset: uint32(off), symbol: imp.symbol, addend: r.Add(),
					})
					continue
				}
				o.dataRelocs = append(o.dataRelocs, wasmObjectReloc{
					typ: wasmRelocMemoryAddrI32, offset: uint32(off), symbol: o.addDataSymbol(r.Sym()), addend: r.Add(),
				})
			case 8:
				binary.LittleEndian.PutUint64(o.data[off:], uint64(r.Add()))
				o.dataRelocs = append(o.dataRelocs, wasmObjectReloc{
					typ: wasmRelocMemoryAddrI64, offset: uint32(off), symbol: o.addDataSymbol(r.Sym()), addend: r.Add(),
				})
			default:
				o.ldr.Errorf(s, "unsupported WebAssembly data address size %d", r.Siz())
			}
		}
	}
}

func (o *wasmExternalObject) cgoFunctionImport(s loader.Sym) wasmExternalImport {
	name := o.ldr.SymName(s)
	for _, imp := range o.imports {
		if imp.name == name && imp.typeIndex == 0 {
			return imp
		}
	}
	o.ldr.Errorf(s, "Cgo function import %s has no WebAssembly object symbol", name)
	return wasmExternalImport{}
}

func (o *wasmExternalObject) encode() []byte {
	var file bytes.Buffer
	file.Write([]byte("\x00asm\x01\x00\x00\x00"))
	sectionIndex := uint32(0)
	writeObjectSection(&file, sectionType, o.typeSection())
	sectionIndex++
	writeObjectSection(&file, sectionImport, o.importSection())
	sectionIndex++
	writeObjectSection(&file, sectionFunction, o.functionSection())
	sectionIndex++
	writeObjectSection(&file, sectionGlobal, o.globalSection())
	sectionIndex++
	writeObjectSection(&file, sectionElement, o.elementSection())
	sectionIndex++
	writeObjectSection(&file, 12, o.dataCountSection())
	sectionIndex++
	codeSection := sectionIndex
	code, codeRelocs := o.codeSection()
	writeObjectSection(&file, sectionCode, code)
	sectionIndex++
	dataSection := sectionIndex
	data, dataStart := o.dataSection()
	dataRelocs := append([]wasmObjectReloc(nil), o.dataRelocs...)
	for i := range dataRelocs {
		dataRelocs[i].offset += dataStart
	}
	writeObjectSection(&file, sectionData, data)
	writeObjectSection(&file, sectionCustom, o.linkingSection())
	writeObjectSection(&file, sectionCustom, relocationSection("reloc.CODE", codeSection, codeRelocs))
	writeObjectSection(&file, sectionCustom, relocationSection("reloc.DATA", dataSection, dataRelocs))
	writeObjectSection(&file, sectionCustom, targetFeaturesSection())
	return file.Bytes()
}

func (o *wasmExternalObject) typeSection() []byte {
	var b bytes.Buffer
	writeUleb128(&b, uint64(len(o.types)))
	for _, typ := range o.types {
		b.WriteByte(0x60)
		writeUleb128(&b, uint64(len(typ.Params)))
		b.Write(typ.Params)
		writeUleb128(&b, uint64(len(typ.Results)))
		b.Write(typ.Results)
	}
	return b.Bytes()
}

func (o *wasmExternalObject) importSection() []byte {
	var b bytes.Buffer
	writeUleb128(&b, uint64(3+len(o.imports)))
	writeName(&b, "env")
	writeName(&b, "__linear_memory")
	b.WriteByte(2)
	b.WriteByte(0)
	writeUleb128(&b, 1)
	writeName(&b, "env")
	writeName(&b, "__indirect_function_table")
	b.WriteByte(1)
	b.WriteByte(0x70)
	b.WriteByte(0)
	writeUleb128(&b, 1)
	writeName(&b, "env")
	writeName(&b, "__stack_pointer")
	b.WriteByte(3)
	b.WriteByte(I32)
	b.WriteByte(1)
	for _, imp := range o.imports {
		writeName(&b, "env")
		writeName(&b, imp.name)
		b.WriteByte(0)
		writeUleb128(&b, uint64(imp.typeIndex))
	}
	return b.Bytes()
}

func (o *wasmExternalObject) functionSection() []byte {
	var b bytes.Buffer
	writeUleb128(&b, uint64(len(o.funcs)))
	for _, fn := range o.funcs {
		writeUleb128(&b, uint64(fn.typeIndex))
	}
	return b.Bytes()
}

func (o *wasmExternalObject) dataCountSection() []byte {
	var b bytes.Buffer
	writeUleb128(&b, 1)
	return b.Bytes()
}

func (o *wasmExternalObject) globalSection() []byte {
	var b bytes.Buffer
	globalTypes := [...]byte{I32, I64, I64, I64, I64, I64, I64, I32}
	writeUleb128(&b, uint64(len(globalTypes)))
	for _, typ := range globalTypes {
		b.WriteByte(typ)
		b.WriteByte(1)
		if typ == I32 {
			writeI32Const(&b, 0)
		} else {
			writeI64Const(&b, 0)
		}
		b.WriteByte(0x0b)
	}
	return b.Bytes()
}

func (o *wasmExternalObject) elementSection() []byte {
	var b bytes.Buffer
	writeUleb128(&b, 1)
	writeUleb128(&b, 0)
	writeI32Const(&b, 1)
	b.WriteByte(0x0b)
	writeUleb128(&b, uint64(len(o.funcs)))
	for i := range o.funcs {
		writeUleb128(&b, uint64(len(o.imports)+i))
	}
	return b.Bytes()
}

func (o *wasmExternalObject) codeSection() ([]byte, []wasmObjectReloc) {
	var b bytes.Buffer
	writeUleb128(&b, uint64(len(o.funcs)))
	var relocs []wasmObjectReloc
	for _, fn := range o.funcs {
		writeUleb128(&b, uint64(len(fn.body)))
		start := uint32(b.Len())
		b.Write(fn.body)
		for _, r := range fn.relocs {
			r.offset += start
			relocs = append(relocs, r)
		}
	}
	return b.Bytes(), relocs
}

func (o *wasmExternalObject) dataSection() ([]byte, uint32) {
	var b bytes.Buffer
	writeUleb128(&b, 1)
	writeUleb128(&b, 0)
	writeI32Const(&b, 0)
	b.WriteByte(0x0b)
	writeUleb128(&b, uint64(len(o.data)))
	start := uint32(b.Len())
	b.Write(o.data)
	return b.Bytes(), start
}

func (o *wasmExternalObject) linkingSection() []byte {
	var b bytes.Buffer
	writeName(&b, "linking")
	writeUleb128(&b, 2)
	var segments bytes.Buffer
	writeUleb128(&segments, 1)
	writeName(&segments, ".data.go")
	writeUleb128(&segments, 4)
	writeUleb128(&segments, wasmSegmentRetain)
	writeSubsection(&b, 5, segments.Bytes())
	var symbols bytes.Buffer
	writeUleb128(&symbols, uint64(len(o.symbols)))
	for _, s := range o.symbols {
		writeLinkingSymbol(&symbols, s)
	}
	writeSubsection(&b, 8, symbols.Bytes())
	return b.Bytes()
}

func writeLinkingSymbol(symbols *bytes.Buffer, s wasmObjectSymbol) {
	symbols.WriteByte(s.kind)
	writeUleb128(symbols, uint64(s.flags))
	switch s.kind {
	case wasmSymFunction, wasmSymGlobal, wasmSymTable:
		writeUleb128(symbols, uint64(s.index))
		if s.flags&wasmSymUndefined == 0 {
			writeName(symbols, s.name)
		}
	case wasmSymData:
		writeName(symbols, s.name)
		if s.flags&wasmSymUndefined == 0 {
			writeUleb128(symbols, 0)
			writeUleb128(symbols, uint64(s.dataOffset))
			writeUleb128(symbols, uint64(s.dataSize))
		}
	}
}

func relocationSection(name string, target uint32, relocs []wasmObjectReloc) []byte {
	relocs = slices.Clone(relocs)
	slices.SortFunc(relocs, func(a, b wasmObjectReloc) int {
		return cmp.Compare(a.offset, b.offset)
	})
	var b bytes.Buffer
	writeName(&b, name)
	writeUleb128(&b, uint64(target))
	writeUleb128(&b, uint64(len(relocs)))
	for _, r := range relocs {
		writeUleb128(&b, uint64(r.typ))
		writeUleb128(&b, uint64(r.offset))
		writeUleb128(&b, uint64(r.symbol))
		switch r.typ {
		case wasmRelocMemoryAddrSLEB, wasmRelocMemoryAddrI32, wasmRelocMemoryAddrSLEB64, wasmRelocMemoryAddrI64:
			writeSleb128(&b, r.addend)
		}
	}
	return b.Bytes()
}

func targetFeaturesSection() []byte {
	features := []string{"atomics", "bulk-memory", "bulk-memory-opt", "call-indirect-overlong", "multivalue", "mutable-globals", "nontrapping-fptoint", "reference-types", "sign-ext"}
	var b bytes.Buffer
	writeName(&b, "target_features")
	writeUleb128(&b, uint64(len(features)))
	for _, feature := range features {
		b.WriteByte('+')
		writeName(&b, feature)
	}
	return b.Bytes()
}

func writeObjectSection(file *bytes.Buffer, id byte, payload []byte) {
	file.WriteByte(id)
	writeUleb128(file, uint64(len(payload)))
	file.Write(payload)
}

func writeSubsection(b *bytes.Buffer, id byte, payload []byte) {
	b.WriteByte(id)
	writeUleb128(b, uint64(len(payload)))
	b.Write(payload)
}

func readUleb(p []byte) (uint64, int) {
	var v uint64
	for i, c := range p {
		v |= uint64(c&0x7f) << (7 * i)
		if c&0x80 == 0 {
			return v, i + 1
		}
	}
	return 0, 0
}

func writeSleb128FixedLength(w *bytes.Buffer, v int64, length int) {
	for i := 0; i < length; i++ {
		c := byte(v & 0x7f)
		v >>= 7
		if i != length-1 {
			c |= 0x80
		}
		w.WriteByte(c)
	}
}
