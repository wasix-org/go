// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package runtime_test

import (
	"runtime"
	"testing"
)

func TestWasixLibcLayouts(t *testing.T) {
	for _, test := range runtime.WasixLibcLayoutsForTest() {
		if test.Got != test.Want {
			t.Errorf("sizeof(%s) = %d, want %d", test.Name, test.Got, test.Want)
		}
	}
}

func TestWasixErrnoValues(t *testing.T) {
	for _, test := range runtime.WasixErrnoValuesForTest() {
		if test.Got != test.Want {
			t.Errorf("%s = %d, want %d", test.Name, test.Got, test.Want)
		}
	}
}
