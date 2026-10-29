// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package abi

const (
	// WasmResumeEntrySize is the size of an entry in runtime.wasmResumeTable.
	WasmResumeEntrySize = 8
	// WasmResumeBlockOffset is the byte offset of the resume block within an entry.
	WasmResumeBlockOffset = 0
	// WasmResumeTableOffset is the byte offset of the function table slot within an entry.
	WasmResumeTableOffset = 4
)
