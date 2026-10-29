// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix

package runtime

var secureMode bool

func initSecureMode() {
	secureMode = libcGetuid(libcSP()) != libcGeteuid(libcSP()) || libcGetgid(libcSP()) != libcGetegid(libcSP())
}

func isSecureMode() bool {
	return secureMode
}
