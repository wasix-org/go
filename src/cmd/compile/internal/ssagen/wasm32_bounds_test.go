// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssagen

import (
	"testing"

	"cmd/compile/internal/ssa"
)

func TestWasmBoundsCheckTable(t *testing.T) {
	seen := make(map[ssa.BoundsKind]bool)
	for _, check := range wasmBoundsChecks {
		if seen[check.kind] {
			t.Errorf("duplicate bounds check kind %v", check.kind)
		}
		seen[check.kind] = true
		if check.name == "" {
			t.Errorf("bounds check kind %v has no runtime function", check.kind)
		}
		if check.kind != ssa.BoundsConvert && !check.extended {
			t.Errorf("bounds check kind %v has no extended runtime function", check.kind)
		}
		if check.kind == ssa.BoundsConvert && check.extended {
			t.Error("array conversion unexpectedly has an extended runtime function")
		}
	}
	for kind := ssa.BoundsKind(0); kind < ssa.BoundsKindCount; kind++ {
		if !seen[kind] {
			t.Errorf("missing bounds check kind %v", kind)
		}
	}
}

func TestWasm32NativeInt64IndexSplit(t *testing.T) {
	lo, hi := index64To32Ops(8)
	if lo != ssa.OpTrunc64to32 || hi != ssa.OpRsh64Ux64 {
		t.Fatalf("ptr32/reg8 index split uses %s/%s, want Trunc64to32/Rsh64Ux64", lo, hi)
	}

	lo, hi = index64To32Ops(4)
	if lo != ssa.OpInt64Lo || hi != ssa.OpInt64Hi {
		t.Fatalf("ptr32/reg4 index split uses %s/%s, want Int64Lo/Int64Hi", lo, hi)
	}
}
