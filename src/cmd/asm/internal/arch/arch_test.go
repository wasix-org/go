// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package arch

import (
	"testing"

	"cmd/internal/sys"
)

func TestWasm32(t *testing.T) {
	a := Set("wasm32", false)
	if a == nil {
		t.Fatal("Set(wasm32) returned nil")
	}
	if a.LinkArch.Arch != sys.ArchWasm32 {
		t.Fatalf("Set(wasm32) selected %v, want ArchWasm32", a.LinkArch.Arch)
	}
	for _, instruction := range []string{"I64Store32", "I32AtomicLoad", "AtomicFence"} {
		if _, ok := a.Instructions[instruction]; !ok {
			t.Errorf("wasm32 instruction set is missing %s", instruction)
		}
	}
}
