// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package runtime

import (
	"internal/runtime/atomic"
	"structs"
	"unsafe"
)

const (
	_EPOLL_CLOEXEC = 0x40000000
	_EFD_CLOEXEC   = 0x40000000
	_EFD_NONBLOCK  = 0x4

	_EPOLLIN    = 0x001
	_EPOLLOUT   = 0x004
	_EPOLLERR   = 0x008
	_EPOLLHUP   = 0x010
	_EPOLLRDHUP = 0x2000
	_EPOLLET    = 1 << 31

	_EPOLL_CTL_ADD = 1
	_EPOLL_CTL_DEL = 2
)

// epoll_data_t contains uint64, so the wasm32 ABI aligns it to eight bytes.
type epollEvent struct {
	_      structs.HostLayout
	events uint32
	_      uint32
	data   uint64
}

type wasixPollToken struct {
	pd  uintptr
	tag uintptr
}

var (
	epfd           int32 = -1
	netpollEventFd uintptr
	netpollWakeSig atomic.Uint32
)

func netpollinit() {
	epfd = libcEpollCreate1(libcSP(), _EPOLL_CLOEXEC)
	if epfd < 0 {
		throw("runtime: epoll_create1 failed")
	}
	efd := libcEventfd(libcSP(), 0, _EFD_CLOEXEC|_EFD_NONBLOCK)
	if efd < 0 {
		throw("runtime: eventfd failed")
	}
	ev := epollEvent{events: _EPOLLIN}
	*(**uintptr)(unsafe.Pointer(&ev.data)) = &netpollEventFd
	if libcEpollCtl(libcSP(), epfd, _EPOLL_CTL_ADD, efd, &ev) != 0 {
		throw("runtime: epoll_ctl failed")
	}
	netpollEventFd = uintptr(efd)
}

func netpollIsPollDescriptor(fd uintptr) bool {
	return fd == uintptr(epfd) || fd == netpollEventFd
}

func netpollopen(fd uintptr, pd *pollDesc) uintptr {
	ev := epollEvent{events: _EPOLLIN | _EPOLLOUT | _EPOLLRDHUP | _EPOLLET}
	// wasix-libc's epoll wrapper preserves data.ptr but not the other bytes
	// of epoll_data_t. Keep the generation in stable non-GC memory instead.
	token := (*wasixPollToken)(persistentalloc(unsafe.Sizeof(wasixPollToken{}), unsafe.Alignof(wasixPollToken{}), &memstats.other_sys))
	token.pd = uintptr(unsafe.Pointer(pd))
	token.tag = pd.fdseq.Load()
	*(**wasixPollToken)(unsafe.Pointer(&ev.data)) = token
	if libcEpollCtl(libcSP(), epfd, _EPOLL_CTL_ADD, int32(fd), &ev) != 0 {
		return uintptr(errno())
	}
	return 0
}

func netpollclose(fd uintptr) uintptr {
	var ev epollEvent
	if libcEpollCtl(libcSP(), epfd, _EPOLL_CTL_DEL, int32(fd), &ev) != 0 {
		return uintptr(errno())
	}
	return 0
}

func netpollarm(*pollDesc, int) {
	throw("runtime: unused")
}

func netpollBreak() {
	if !netpollWakeSig.CompareAndSwap(0, 1) {
		return
	}
	one := uint64(1)
	for {
		n := write(netpollEventFd, noescape(unsafe.Pointer(&one)), 8)
		if n == 8 {
			return
		}
		if n == -_EINTR {
			continue
		}
		if n == -_EAGAIN {
			return
		}
		throw("runtime: netpollBreak write failed")
	}
}

func netpoll(delay int64) (gList, int32) {
	if epfd == -1 {
		return gList{}, 0
	}
	waitms := int32(-1)
	if delay == 0 {
		waitms = 0
	} else if delay > 0 && delay < 1e6 {
		waitms = 1
	} else if delay >= 1e6 && delay < 1e15 {
		waitms = int32(delay / 1e6)
	} else if delay >= 1e15 {
		waitms = 1e9
	}

	var events [128]epollEvent
retry:
	n := libcEpollWait(libcSP(), epfd, &events[0], int32(len(events)), waitms)
	if n < 0 {
		if errno() != _EINTR {
			throw("runtime: epoll_wait failed")
		}
		if waitms > 0 {
			return gList{}, 0
		}
		goto retry
	}

	var toRun gList
	delta := int32(0)
	for i := int32(0); i < n; i++ {
		ev := &events[i]
		if ev.events == 0 {
			continue
		}
		if *(**uintptr)(unsafe.Pointer(&ev.data)) == &netpollEventFd {
			if delay != 0 {
				var one uint64
				read(int32(netpollEventFd), noescape(unsafe.Pointer(&one)), 8)
				netpollWakeSig.Store(0)
			}
			continue
		}
		mode := int32(0)
		if ev.events&(_EPOLLIN|_EPOLLRDHUP|_EPOLLHUP|_EPOLLERR) != 0 {
			mode += 'r'
		}
		if ev.events&(_EPOLLOUT|_EPOLLHUP|_EPOLLERR) != 0 {
			mode += 'w'
		}
		if mode != 0 {
			token := *(**wasixPollToken)(unsafe.Pointer(&ev.data))
			pd := (*pollDesc)(unsafe.Pointer(token.pd))
			tag := token.tag
			if pd.fdseq.Load() == tag {
				pd.setEventErr(ev.events == _EPOLLERR, tag)
				delta += netpollready(&toRun, pd, mode)
			}
		}
	}
	return toRun, delta
}
