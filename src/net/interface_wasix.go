// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix

package net

import "syscall"

func interfaceTable(ifindex int) ([]Interface, error) {
	return nil, syscall.ENOSYS
}

func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, syscall.ENOSYS
}

func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, syscall.ENOSYS
}
