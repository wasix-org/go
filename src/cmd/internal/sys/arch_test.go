// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sys

import (
	"testing"
)

func TestArchInFamily(t *testing.T) {
	if got, want := ArchPPC64LE.InFamily(AMD64), false; got != want {
		t.Errorf("Got ArchPPC64LE.InFamily(AMD64) = %v, want %v", got, want)
	}
	if got, want := ArchPPC64LE.InFamily(PPC64), true; got != want {
		t.Errorf("Got ArchPPC64LE.InFamily(PPC64) = %v, want %v", got, want)
	}
	if got, want := ArchPPC64LE.InFamily(AMD64, RISCV64), false; got != want {
		t.Errorf("Got ArchPPC64LE.InFamily(AMD64, RISCV64) = %v, want %v", got, want)
	}
	if got, want := ArchPPC64LE.InFamily(AMD64, PPC64), true; got != want {
		t.Errorf("Got ArchPPC64LE.InFamily(AMD64, PPC64) = %v, want %v", got, want)
	}
}

func TestArchWasm32(t *testing.T) {
	if !ArchWasm32.InFamily(Wasm) {
		t.Fatal("ArchWasm32 is not in the Wasm family")
	}
	if got, want := ArchWasm32.PtrSize, 4; got != want {
		t.Errorf("ArchWasm32.PtrSize = %d, want %d", got, want)
	}
	if got, want := ArchWasm32.RegSize, 8; got != want {
		t.Errorf("ArchWasm32.RegSize = %d, want %d", got, want)
	}
	if ArchWasm32 == ArchWasm {
		t.Fatal("ArchWasm32 aliases ArchWasm")
	}
}
