// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package escape

import (
	"testing"

	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

func TestHeapAllocReasonAllowsRegisterAlignedStackValue(t *testing.T) {
	oldPtrSize, oldRegSize := types.PtrSize, types.RegSize
	t.Cleanup(func() {
		types.PtrSize = oldPtrSize
		types.RegSize = oldRegSize
	})
	types.PtrSize = 4
	types.RegSize = 8

	n := ir.NewNameAt(src.NoXPos, &types.Sym{Name: "x"}, types.Types[types.TFLOAT64])
	n.Class = ir.PAUTO
	if reason := HeapAllocReason(n); reason != "" {
		t.Fatalf("8-byte aligned stack value rejected for ptr4/reg8: %s", reason)
	}
}
