// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package runtime

import "unsafe"

func Pipe() (r, w int32, errno int32) {
	var fds [2]int32
	errno = syscall_pipe2(&fds, 0)
	return fds[0], fds[1], errno
}

func WasixLibcLayoutsForTest() []struct {
	Name      string
	Got, Want uintptr
} {
	return []struct {
		Name      string
		Got, Want uintptr
	}{
		{"pthread_t", unsafe.Sizeof(pthread(0)), 4},
		{"pthread_attr_t", unsafe.Sizeof(pthreadattr{}), 36},
		{"sem_t", unsafe.Sizeof(semt{}), 16},
		{"timespec", unsafe.Sizeof(timespec{}), 16},
		{"epoll_event", unsafe.Sizeof(epollEvent{}), 16},
		{"epoll_event alignment", unsafe.Alignof(epollEvent{}), 8},
		{"epoll token", unsafe.Sizeof(wasixPollToken{}), 8},
		{"sigset_t", unsafe.Sizeof(sigset{}), 8},
		{"sigaction", unsafe.Sizeof(sigactiont{}), 20},
		{"sigaction mask offset", unsafe.Offsetof(sigactiont{}.mask), 4},
		{"sigaction flags offset", unsafe.Offsetof(sigactiont{}.flags), 12},
		{"sigaction restorer offset", unsafe.Offsetof(sigactiont{}.restorer), 16},
	}
}

func WasixErrnoValuesForTest() []struct {
	Name      string
	Got, Want int
} {
	return []struct {
		Name      string
		Got, Want int
	}{
		{"EAGAIN", _EAGAIN, 6},
		{"EBADF", _EBADF, 8},
		{"EINTR", _EINTR, 27},
		{"EINVAL", _EINVAL, 28},
		{"ENOMEM", _ENOMEM, 48},
		{"ETIMEDOUT", _ETIMEDOUT, 73},
	}
}
