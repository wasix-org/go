// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cgo && wasix && wasm32

package runtime_test

import "testing"

func TestWasixCgoArchitecture(t *testing.T) {
	got := runTestProg(t, "testprogwasixcgo", "")
	if want := "OK\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWasixSignalDefaultActions(t *testing.T) {
	exe, err := buildTestProg(t, "testprogwasixcgo")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"default-signal", "notify-stop-default", "sigpipe-default"} {
		t.Run(mode, func(t *testing.T) {
			if output, err := runBuiltTestProgErr(t, exe, mode); err == nil {
				t.Fatalf("process survived %s; output: %q", mode, output)
			}
		})
	}
}
