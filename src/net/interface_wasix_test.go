// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix

package net

import (
	"errors"
	"syscall"
	"testing"
)

func TestWasixInterfaceEnumerationUnsupported(t *testing.T) {
	if _, err := Interfaces(); !errors.Is(err, syscall.ENOSYS) {
		t.Fatalf("Interfaces error = %v, want ENOSYS", err)
	}
	if _, err := InterfaceAddrs(); !errors.Is(err, syscall.ENOSYS) {
		t.Fatalf("InterfaceAddrs error = %v, want ENOSYS", err)
	}
}
