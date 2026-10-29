// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package syscall_test

import (
	"syscall"
	"testing"
	"unsafe"
)

func TestWasixABILayout(t *testing.T) {
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Timespec", unsafe.Sizeof(syscall.Timespec{}), 16},
		{"Timeval", unsafe.Sizeof(syscall.Timeval{}), 16},
		{"Stat_t", unsafe.Sizeof(syscall.Stat_t{}), 144},
		{"Rusage", unsafe.Sizeof(syscall.Rusage{}), 152},
		{"Iovec", unsafe.Sizeof(syscall.Iovec{}), 8},
		{"Msghdr", unsafe.Sizeof(syscall.Msghdr{}), 28},
		{"Sigaction_t", unsafe.Sizeof(syscall.Sigaction_t{}), 20},
		{"RawSockaddrAny", unsafe.Sizeof(syscall.RawSockaddrAny{}), 48},
		{"Stat_t.Mode", unsafe.Offsetof(syscall.Stat_t{}.Mode), 24},
		{"Stat_t.Size", unsafe.Offsetof(syscall.Stat_t{}.Size), 48},
		{"Stat_t.Atim", unsafe.Offsetof(syscall.Stat_t{}.Atim), 72},
		{"Rusage.X__reserved", unsafe.Offsetof(syscall.Rusage{}.X__reserved), 88},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s = %d bytes, want %d", test.name, test.got, test.want)
		}
	}
}

func TestWasixConstants(t *testing.T) {
	if syscall.O_RDONLY != 0x04000000 || syscall.O_CLOEXEC != 0x40000000 {
		t.Fatalf("open constants do not match wasix-libc")
	}
	if syscall.AF_INET != 1 || syscall.AF_INET6 != 2 || syscall.AF_UNIX != 3 {
		t.Fatalf("address-family constants do not match wasix-libc")
	}
	if syscall.SOL_SOCKET != 0x7fffffff || syscall.SO_ERROR != 11 {
		t.Fatalf("socket-option constants do not match wasix-libc")
	}
	if syscall.SHUT_RD != 1 || syscall.SHUT_WR != 2 || syscall.SHUT_RDWR != 3 {
		t.Fatalf("shutdown constants do not match wasix-libc")
	}
	if syscall.RUSAGE_SELF != 1 || syscall.RUSAGE_CHILDREN != 2 {
		t.Fatalf("rusage constants do not match wasix-libc")
	}
}
