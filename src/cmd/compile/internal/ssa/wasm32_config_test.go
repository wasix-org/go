// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"testing"

	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/sys"
)

func TestWasm32ConfigLayout(t *testing.T) {
	linkArch := obj.LinkArch{Arch: sys.ArchWasm32}
	config := NewConfig("wasm32", Types{}, obj.Linknew(&linkArch), false, false)
	if config.PtrSize != 4 || config.RegSize != 8 {
		t.Fatalf("wasm32 SSA layout is ptr=%d reg=%d, want ptr=4 reg=8", config.PtrSize, config.RegSize)
	}
	if config.lowerBlock == nil || config.lowerValue == nil {
		t.Fatal("wasm32 did not select the Wasm lowering rules")
	}
}

func TestWasm32LowersInt64Halves(t *testing.T) {
	linkArch := obj.LinkArch{Arch: sys.ArchWasm32}
	config := NewConfig("wasm32", testTypes, obj.Linknew(&linkArch), false, false)
	conf := &Conf{config: config, tb: t}
	fun := conf.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpConst64, config.Types.UInt64, 1<<32|3, nil),
		Valu("lo", OpInt64Lo, config.Types.UInt32, 0, nil, "x"),
		Valu("hi", OpInt64Hi, config.Types.UInt32, 0, nil, "x"),
		Goto("exit")),
		Bloc("exit", Ret("mem")))

	lo := fun.values["lo"]
	if !rewriteValueWasm(lo) || lo.Op != OpCopy || lo.Args[0] != fun.values["x"] {
		t.Fatalf("Int64Lo lowered to %s, want Copy", lo.LongString())
	}
	hi := fun.values["hi"]
	if !rewriteValueWasm(hi) || hi.Op != OpWasmI64ShrU || len(hi.Args) != 2 || hi.Args[1].Op != OpWasmI64Const || hi.Args[1].AuxInt != 32 {
		t.Fatalf("Int64Hi lowered to %s, want I64ShrU by 32", hi.LongString())
	}
}
