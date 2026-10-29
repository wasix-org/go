// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package pprof

import (
	"bytes"
	"testing"
)

func TestAddMaxRSSOmitsUnavailableMeasurement(t *testing.T) {
	var output bytes.Buffer
	addMaxRSS(&output)
	if output.Len() != 0 {
		t.Fatalf("addMaxRSS output = %q, want no MaxRSS claim", output.String())
	}
}
