// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix && !wasix

package runtime

func checkfdsConstants() (openMode, badFD int32) {
	return 0x02, 0x09
}
