// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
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

func TestLoopReschedChecksUseCooperativePreempt(t *testing.T) {
	c := testConfig(t)
	fun := c.Fun("entry",
		Bloc("entry",
			Valu("mem0", OpInitMem, types.TypeMem, 0, nil),
			Goto("loop")),
		Bloc("loop",
			Valu("mem", OpPhi, types.TypeMem, 0, nil, "mem0", "mem"),
			Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil),
			If("cond", "loop", "exit")),
		Bloc("exit", Exit("mem")),
	)
	fun.f.Config.arch = "wasm32"
	fun.f.ABIDefault = c.config.ABI0

	insertLoopReschedChecks(fun.f)

	var calls []*Value
	for _, block := range fun.f.Blocks {
		for _, value := range block.Values {
			if value.Op == OpStaticCall {
				calls = append(calls, value)
			}
		}
	}
	if len(calls) != 1 {
		t.Fatalf("inserted %d rescheduling calls, want 1", len(calls))
	}
	if got := calls[0].Aux.(*AuxCall).Fn.Name; got != "cooperativePreempt" {
		t.Fatalf("rescheduling call target = %q, want cooperativePreempt", got)
	}
}
