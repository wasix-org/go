// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package wasm

import (
	"bytes"
	"testing"

	"cmd/internal/obj"
	"cmd/internal/sys"
	"internal/abi"
)

func TestResumeAddressLayout(t *testing.T) {
	if ResumeAddressSize != sys.ArchWasm.RegSize || ResumeAddressSize != sys.ArchWasm32.RegSize {
		t.Fatalf("continuation size %d does not match wasm register sizes", ResumeAddressSize)
	}
	if ResumeAddressSize == sys.ArchWasm32.PtrSize {
		t.Fatal("wasm32 continuation address collapsed to pointer width")
	}
	if abi.WasmResumeEntrySize != 8 || abi.WasmResumeBlockOffset != 0 || abi.WasmResumeTableOffset != 4 {
		t.Fatalf("wasm32 resume entry layout = size %d, offsets %d/%d; want 8, 0/4",
			abi.WasmResumeEntrySize, abi.WasmResumeBlockOffset, abi.WasmResumeTableOffset)
	}
}

func TestIndirectCallResumeMapping(t *testing.T) {
	oldResumeTable := wasmResumeTable
	wasmResumeTable = &obj.LSym{Name: "runtime.wasmResumeTable"}
	t.Cleanup(func() { wasmResumeTable = oldResumeTable })

	newAppender := func() (*obj.Prog, func(*obj.Prog, obj.As, ...obj.Addr) *obj.Prog) {
		head := &obj.Prog{As: obj.ANOP}
		appendp := func(p *obj.Prog, as obj.As, args ...obj.Addr) *obj.Prog {
			if p.As != obj.ANOP {
				p.Link = new(obj.Prog)
				p = p.Link
			}
			p.As = as
			if len(args) == 1 {
				if unaryDst[as] {
					p.To = args[0]
				} else {
					p.From = args[0]
				}
			}
			return p
		}
		return head, appendp
	}

	head, appendp := newAppender()
	appendIndirectCall(sys.ArchWasm32, head, appendp)
	want := []obj.As{
		AI32WrapI64, ASet,
		AGet, AI32Const, AI32Mul, AI32Const, AI32Add, AI32Load,
		AGet, AI32Const, AI32Mul, AI32Const, AI32Add, AI32Load,
		ACallIndirect,
	}
	var got []obj.As
	var progs []*obj.Prog
	for p := head; p != nil; p = p.Link {
		got = append(got, p.As)
		progs = append(progs, p)
	}
	if len(got) != len(want) {
		t.Fatalf("wasm32 indirect call has %d instructions, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("wasm32 indirect call instruction %d = %v, want %v", i, got[i], want[i])
		}
	}
	if progs[1].To.Reg != REG_PC_B {
		t.Fatalf("wasm32 indirect call saves PC in register %d, want PC_B", progs[1].To.Reg)
	}
	if progs[7].From.Offset != abi.WasmResumeBlockOffset || progs[13].From.Offset != abi.WasmResumeTableOffset {
		t.Fatalf("wasm32 indirect call loads offsets %d/%d, want %d/%d",
			progs[7].From.Offset, progs[13].From.Offset, abi.WasmResumeBlockOffset, abi.WasmResumeTableOffset)
	}
	if progs[3].From.Offset != abi.WasmResumeEntrySize || progs[9].From.Offset != abi.WasmResumeEntrySize {
		t.Fatal("wasm32 indirect call uses the wrong resume entry stride")
	}
	if progs[5].From.Sym != wasmResumeTable || progs[11].From.Sym != wasmResumeTable {
		t.Fatal("wasm32 indirect call does not address runtime.wasmResumeTable")
	}

	head, appendp = newAppender()
	appendIndirectCall(sys.ArchWasm, head, appendp)
	want = []obj.As{AI64Const, AI64ShrU, AI32WrapI64, ASet, AI32Const, AGet, ACallIndirect}
	got = got[:0]
	for p := head; p != nil; p = p.Link {
		got = append(got, p.As)
	}
	if len(got) != len(want) {
		t.Fatalf("stock wasm indirect call has %d instructions, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("stock wasm indirect call instruction %d = %v, want %v", i, got[i], want[i])
		}
	}
	if head.From.Offset != legacyResumePCBlockBits {
		t.Fatalf("stock wasm resume shift = %d, want %d", head.From.Offset, legacyResumePCBlockBits)
	}
}

func TestGoStackPointerFieldRoundTrip(t *testing.T) {
	want := obj.WasmFuncType{Params: []obj.WasmField{{Type: obj.WasmGoStackPointer, Offset: 24}}}
	var encoded bytes.Buffer
	want.Write(&encoded)
	var got obj.WasmFuncType
	got.Read(encoded.Bytes())
	if len(got.Params) != 1 || got.Params[0] != want.Params[0] {
		t.Fatalf("WasmFuncType round trip = %#v, want %#v", got, want)
	}
}
