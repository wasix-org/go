// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"strings"
	"testing"
)

func TestWasm32Sizes(t *testing.T) {
	if got := ptrSizeMap["wasm32"]; got != 4 {
		t.Errorf("ptrSizeMap[wasm32] = %d, want 4", got)
	}
	if got := intSizeMap["wasm32"]; got != 4 {
		t.Errorf("intSizeMap[wasm32] = %d, want 4", got)
	}
}

func TestWasm32CgoFrameUsesRegisterAlignment(t *testing.T) {
	intType := &Type{Size: 4, Align: 4, C: c("int")}
	p := &Package{PtrSize: 4, IntSize: 4, RegSize: 8}
	got, size := p.structType(&Name{FuncType: &FuncType{
		Params: []*Type{intType},
		Result: intType,
	}})
	if size != 16 {
		t.Fatalf("one-argument wasm32 cgo frame size = %d, want 16", size)
	}
	for _, padding := range []string{"char __pad4[4]", "char __pad12[4]"} {
		if !strings.Contains(got, padding) {
			t.Errorf("wasm32 cgo frame missing %q:\n%s", padding, got)
		}
	}
}
