// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"internal/buildcfg"
	"testing"
)

func TestWasm32LoopReschedChecks(t *testing.T) {
	if !loopReschedChecksEnabled(&Config{arch: "wasm32"}) {
		t.Fatal("wasm32 must insert cooperative loop rescheduling checks")
	}
	if got := loopReschedChecksEnabled(&Config{arch: "wasm"}); got != buildcfg.Experiment.PreemptibleLoops {
		t.Fatalf("wasm loop rescheduling checks enabled = %v, want experiment setting %v", got, buildcfg.Experiment.PreemptibleLoops)
	}
}
