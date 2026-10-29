// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package runtime

import "unsafe"

// Go and libc share one linear memory. libc's mmap allocator is the single
// authority for reserving address ranges; the Go heap must not grow linear
// memory directly or maintain an independent break.

//go:nosplit
func sysAllocOS(n uintptr, _ string) unsafe.Pointer {
	p, _ := mmap(nil, n, _PROT_READ|_PROT_WRITE, _MAP_ANON|_MAP_PRIVATE, -1, 0)
	return p
}

func sysUnusedOS(unsafe.Pointer, uintptr) {}

func sysUsedOS(unsafe.Pointer, uintptr)             {}
func sysHugePageOS(unsafe.Pointer, uintptr)         {}
func sysNoHugePageOS(unsafe.Pointer, uintptr)       {}
func sysHugePageCollapseOS(unsafe.Pointer, uintptr) {}

//go:nosplit
func sysFreeOS(v unsafe.Pointer, n uintptr) {
	munmap(v, n)
}

func sysFaultOS(v unsafe.Pointer, n uintptr) {
	mmap(v, n, _PROT_NONE, _MAP_ANON|_MAP_PRIVATE|_MAP_FIXED, -1, 0)
}

func sysReserveOS(v unsafe.Pointer, n uintptr, _ string) unsafe.Pointer {
	p, _ := mmap(v, n, _PROT_READ|_PROT_WRITE, _MAP_ANON|_MAP_PRIVATE, -1, 0)
	return p
}

func sysMapOS(unsafe.Pointer, uintptr, string) {}

func needZeroAfterSysUnusedOS() bool { return true }

func mmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (unsafe.Pointer, int) {
	p := libcMmap(libcSP(), addr, n, prot, flags, fd, int64(off))
	if uintptr(p) == ^uintptr(0) {
		return nil, int(errno())
	}
	return p, 0
}

func munmap(addr unsafe.Pointer, n uintptr) {
	libcMunmap(libcSP(), addr, n)
}
