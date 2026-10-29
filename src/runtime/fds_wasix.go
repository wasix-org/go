// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix

package runtime

func checkfdsConstants() (openMode, badFD int32) {
	return _O_RDWR, _EBADF
}
