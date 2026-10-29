// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm32

package runtime

// pause retains the existing wasm continuation ABI. Each WASIX pthread has a
// separate module instance, so SP, CTXT, and g globals are naturally per-M.
func pause(newsp uintptr)
