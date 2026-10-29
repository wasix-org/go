// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package runtime

import "structs"

const (
	_EAGAIN    = 6
	_EBADF     = 8
	_EINTR     = 27
	_EINVAL    = 28
	_ENOMEM    = 48
	_ETIMEDOUT = 73

	_O_RDONLY   = 0x04000000
	_O_WRONLY   = 0x10000000
	_O_RDWR     = _O_RDONLY | _O_WRONLY
	_O_CREAT    = 0x00001000
	_O_TRUNC    = 0x00008000
	_O_NONBLOCK = 0x4
	_O_CLOEXEC  = 0x40000000

	_F_GETFL         = 3
	_F_SETFL         = 4
	_F_DUPFD         = 5
	_F_DUPFD_CLOEXEC = 6

	_PROT_NONE  = 0
	_PROT_READ  = 1
	_PROT_WRITE = 2

	_MAP_PRIVATE = 0x02
	_MAP_FIXED   = 0x10
	_MAP_ANON    = 0x20

	_MADV_DONTNEED = 4

	_CLOCK_REALTIME           = 0
	_CLOCK_MONOTONIC          = 1
	_CLOCK_PROCESS_CPUTIME_ID = 2

	_SC_PAGESIZE         = 30
	_SC_NPROCESSORS_ONLN = 84

	_PTHREAD_CREATE_DETACHED = 1
)

// These definitions mirror the wasm32 wasix-libc headers. Keep
// the size assertions in defs_wasix_wasm32_test.go in sync with the pinned
// sysroot when it changes.
type pthread uintptr

type pthreadattr struct {
	_     structs.HostLayout
	words [9]uint32
}

type semt struct {
	_     structs.HostLayout
	value [4]int32
}

type timespec struct {
	_       structs.HostLayout
	tv_sec  int64
	tv_nsec int32
	_       int32
}
