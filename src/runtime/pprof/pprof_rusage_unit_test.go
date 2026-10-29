// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix

package pprof

import "testing"

func TestMaxRSSUnitWasix(t *testing.T) {
	if got := maxRSSUnit("wasix"); got != 1 {
		t.Fatalf("maxRSSUnit(wasix) = %d, want 1", got)
	}
}
