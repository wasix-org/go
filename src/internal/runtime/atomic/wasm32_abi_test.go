// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package atomic_test

import (
	"os"
	"strings"
	"testing"
)

func TestWasm32AssemblyResultOffsets(t *testing.T) {
	source, err := os.ReadFile("atomic_wasm32.s")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	for _, want := range []string{
		"TEXT ·Load(SB), NOSPLIT, $0-12",
		"MOVW R1, ret+8(FP)",
		"TEXT ·Cas(SB), NOSPLIT, $0-17",
		"MOVB R3, ret+16(FP)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("wasm32 atomic ABI is missing %q", want)
		}
	}
}
