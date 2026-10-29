// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package wasm

const (
	// ResumeAddressSize is the size of a continuation address on the Go stack.
	ResumeAddressSize = 8

	// legacyResumePCBlockBits is the resumable-block width used by the stock
	// wasm architecture's table-index PC encoding.
	legacyResumePCBlockBits = 16
)
