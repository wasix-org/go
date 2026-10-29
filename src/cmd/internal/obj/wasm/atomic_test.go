// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package wasm

import (
	"bytes"
	"testing"

	"cmd/internal/obj"
)

func TestAtomicEncodings(t *testing.T) {
	want := map[obj.As]atomicEncoding{
		AI32AtomicLoad:       {0x10, 2},
		AI64AtomicLoad:       {0x11, 3},
		AI32AtomicLoad8U:     {0x12, 0},
		AI32AtomicStore:      {0x17, 2},
		AI64AtomicStore:      {0x18, 3},
		AI32AtomicStore8:     {0x19, 0},
		AI32AtomicRmwAdd:     {0x1e, 2},
		AI64AtomicRmwAdd:     {0x1f, 3},
		AI32AtomicRmwAnd:     {0x2c, 2},
		AI32AtomicRmw8AndU:   {0x2e, 0},
		AI32AtomicRmwOr:      {0x33, 2},
		AI32AtomicRmw8OrU:    {0x35, 0},
		AI32AtomicRmwXchg:    {0x41, 2},
		AI64AtomicRmwXchg:    {0x42, 3},
		AI32AtomicRmw8XchgU:  {0x43, 0},
		AI32AtomicRmwCmpxchg: {0x48, 2},
		AI64AtomicRmwCmpxchg: {0x49, 3},
	}
	if len(atomicEncodings) != len(want) {
		t.Fatalf("atomic encoding count = %d, want %d", len(atomicEncodings), len(want))
	}
	for as, enc := range want {
		if got := atomicEncodings[as]; got != enc {
			t.Errorf("encoding for %s = %#v, want %#v", as, got, enc)
		}
		var got bytes.Buffer
		writeOpcode(&got, as)
		if gotBytes := got.Bytes(); len(gotBytes) != 2 || gotBytes[0] != 0xfe || gotBytes[1] != byte(enc.opcode) {
			t.Errorf("opcode for %s = % x, want fe %02x", as, gotBytes, enc.opcode)
		}
		if got := align(as); got != enc.align {
			t.Errorf("alignment for %s = %d, want %d", as, got, enc.align)
		}
	}
}

func TestAtomicOperandDirections(t *testing.T) {
	for _, as := range []obj.As{AI32AtomicLoad, AI64AtomicLoad, AI32AtomicLoad8U} {
		if unaryDst[as] {
			t.Errorf("load %s uses destination operand", as)
		}
	}
	for as := range atomicEncodings {
		if as == AI32AtomicLoad || as == AI64AtomicLoad || as == AI32AtomicLoad8U {
			continue
		}
		if !unaryDst[as] {
			t.Errorf("store/RMW %s does not use destination operand", as)
		}
	}
}

func TestAtomicFenceOpcode(t *testing.T) {
	var got bytes.Buffer
	writeOpcode(&got, AAtomicFence)
	if !bytes.Equal(got.Bytes(), []byte{0xfe, 0x03}) {
		t.Fatalf("AtomicFence opcode = % x, want fe 03", got.Bytes())
	}
	if unaryDst[AAtomicFence] {
		t.Fatal("AtomicFence uses an operand")
	}
}

func TestAtomicNames(t *testing.T) {
	want := map[obj.As]string{
		AAtomicFence:         "AtomicFence",
		AI32AtomicLoad:       "I32AtomicLoad",
		AI64AtomicLoad:       "I64AtomicLoad",
		AI32AtomicLoad8U:     "I32AtomicLoad8U",
		AI32AtomicStore:      "I32AtomicStore",
		AI64AtomicStore:      "I64AtomicStore",
		AI32AtomicStore8:     "I32AtomicStore8",
		AI32AtomicRmwAdd:     "I32AtomicRmwAdd",
		AI64AtomicRmwAdd:     "I64AtomicRmwAdd",
		AI32AtomicRmwAnd:     "I32AtomicRmwAnd",
		AI32AtomicRmw8AndU:   "I32AtomicRmw8AndU",
		AI32AtomicRmwOr:      "I32AtomicRmwOr",
		AI32AtomicRmw8OrU:    "I32AtomicRmw8OrU",
		AI32AtomicRmwXchg:    "I32AtomicRmwXchg",
		AI64AtomicRmwXchg:    "I64AtomicRmwXchg",
		AI32AtomicRmw8XchgU:  "I32AtomicRmw8XchgU",
		AI32AtomicRmwCmpxchg: "I32AtomicRmwCmpxchg",
		AI64AtomicRmwCmpxchg: "I64AtomicRmwCmpxchg",
	}
	for as, name := range want {
		if got := Anames[as-obj.ABaseWasm]; got != name {
			t.Errorf("name for opcode %d = %q, want %q", as, got, name)
		}
	}
}
