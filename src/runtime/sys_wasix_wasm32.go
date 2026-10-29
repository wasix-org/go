// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package runtime

import "unsafe"

// A libc import has a runtime-only first argument. The wasm import wrapper
// omits csp from the C signature and switches __stack_pointer to *csp around
// the call. A nil csp uses the current system stack during early startup or
// while the caller is already running on g0.

//go:nosplit
//go:linkname libcSP
func libcSP() *uintptr {
	gp := getg()
	if gp == nil || gp.m == nil || gp == gp.m.g0 {
		return nil
	}
	return &gp.m.g0.sched.sp
}

//go:wasmimport libc pthread_attr_init
//go:noescape
func libcPthreadAttrInit(csp *uintptr, attr *pthreadattr) int32

//go:wasmimport libc pthread_attr_destroy
//go:noescape
func libcPthreadAttrDestroy(csp *uintptr, attr *pthreadattr) int32

//go:wasmimport libc pthread_attr_getstacksize
//go:noescape
func libcPthreadAttrGetstacksize(csp *uintptr, attr *pthreadattr, size *uintptr) int32

//go:wasmimport libc pthread_attr_setstacksize
//go:noescape
func libcPthreadAttrSetstacksize(csp *uintptr, attr *pthreadattr, size uintptr) int32

//go:wasmimport libc pthread_attr_setdetachstate
//go:noescape
func libcPthreadAttrSetdetachstate(csp *uintptr, attr *pthreadattr, state int32) int32

//go:wasmimport libc pthread_create
//go:noescape
func libcPthreadCreate(csp *uintptr, thread *pthread, attr *pthreadattr, start uintptr, arg unsafe.Pointer) int32

//go:wasmimport libc pthread_self
//go:noescape
func libcPthreadSelf(csp *uintptr) pthread

//go:wasmimport libc pthread_sigmask
//go:noescape
func libcPthreadSigmask(csp *uintptr, how int32, set, old *sigset) int32

//go:wasmimport libc sigaction
//go:noescape
func libcSigaction(csp *uintptr, sig int32, action, old *sigactiont) int32

//go:wasmimport libc __wasm_sigaction
//go:noescape
func libcWasmSigaction(csp *uintptr, sig, disposition int32) int32

//go:wasmimport libc __wasi_callback_signal
//go:noescape
func libcCallbackSignal(csp *uintptr, name *byte)

//go:wasmimport libc raise
//go:noescape
func libcRaise(csp *uintptr, sig int32) int32

//go:wasmimport libc sem_init
//go:noescape
func libcSemInit(csp *uintptr, sem *semt, pshared int32, value uint32) int32

//go:wasmimport libc sem_destroy
//go:noescape
func libcSemDestroy(csp *uintptr, sem *semt) int32

//go:wasmimport libc sem_wait
//go:noescape
func libcSemWait(csp *uintptr, sem *semt) int32

//go:wasmimport libc sem_timedwait
//go:noescape
func libcSemTimedwait(csp *uintptr, sem *semt, deadline *timespec) int32

//go:wasmimport libc sem_post
//go:noescape
func libcSemPost(csp *uintptr, sem *semt) int32

//go:wasmimport libc sched_yield
//go:noescape
func libcSchedYield(csp *uintptr) int32

//go:wasmimport libc sysconf
//go:noescape
func libcSysconf(csp *uintptr, name int32) int32

//go:wasmimport libc clock_gettime
//go:noescape
func libcClockGettime(csp *uintptr, clock int32, ts *timespec) int32

//go:wasmimport libc nanosleep
//go:noescape
func libcNanosleep(csp *uintptr, requested, remaining *timespec) int32

//go:wasmimport libc __errno_location
//go:noescape
func libcErrnoLocation(csp *uintptr) *int32

//go:wasmimport libc __wasilibc_get_environ
//go:noescape
func libcGetEnviron(csp *uintptr) **byte

//go:wasmimport libc _Exit
//go:noescape
func libcExit(csp *uintptr, code int32)

//go:wasmimport libc write
//go:noescape
func libcWrite(csp *uintptr, fd int32, p unsafe.Pointer, n uintptr) int32

//go:wasmimport libc read
//go:noescape
func libcRead(csp *uintptr, fd int32, p unsafe.Pointer, n uintptr) int32

//go:wasmimport libc __wasilibc_open_nomode
//go:noescape
func libcOpen(csp *uintptr, name *byte, mode int32) int32

//go:wasmimport libc close
//go:noescape
func libcClose(csp *uintptr, fd int32) int32

//go:wasmimport libc pipe
//go:noescape
func libcPipe(csp *uintptr, fds *[2]int32) int32

//go:wasmimport libc fcntl
//go:noescape
func libcFcntl(csp *uintptr, fd, cmd int32, arg unsafe.Pointer) int32

//go:wasmimport libc epoll_create1
//go:noescape
func libcEpollCreate1(csp *uintptr, flags int32) int32

//go:wasmimport libc epoll_ctl
//go:noescape
func libcEpollCtl(csp *uintptr, epfd, op, fd int32, event *epollEvent) int32

//go:wasmimport libc epoll_wait
//go:noescape
func libcEpollWait(csp *uintptr, epfd int32, events *epollEvent, count, timeout int32) int32

//go:wasmimport libc eventfd
//go:noescape
func libcEventfd(csp *uintptr, initial uint32, flags int32) int32

//go:wasmimport libc mmap
//go:noescape
func libcMmap(csp *uintptr, addr unsafe.Pointer, n uintptr, prot, flags, fd int32, offset int64) unsafe.Pointer

//go:wasmimport libc munmap
//go:noescape
func libcMunmap(csp *uintptr, addr unsafe.Pointer, n uintptr) int32

//go:wasmimport libc getuid
//go:noescape
func libcGetuid(csp *uintptr) uint32

//go:wasmimport libc geteuid
//go:noescape
func libcGeteuid(csp *uintptr) uint32

//go:wasmimport libc getgid
//go:noescape
func libcGetgid(csp *uintptr) uint32

//go:wasmimport libc getegid
//go:noescape
func libcGetegid(csp *uintptr) uint32

//go:nosplit
func errno() int32 {
	return *libcErrnoLocation(libcSP())
}

//go:linkname syscall_processCPUTime syscall.processCPUTime
func syscall_processCPUTime(sec *int64, nsec *int32) int32 {
	var ts timespec
	if libcClockGettime(libcSP(), _CLOCK_PROCESS_CPUTIME_ID, &ts) != 0 {
		return errno()
	}
	*sec = ts.tv_sec
	*nsec = ts.tv_nsec
	return 0
}

//go:linkname syscall_pipe2 syscall.pipe2
func syscall_pipe2(fds *[2]int32, flags int32) int32 {
	if flags&^(_O_CLOEXEC|_O_NONBLOCK) != 0 {
		return _EINVAL
	}
	if libcPipe(libcSP(), fds) != 0 {
		return errno()
	}
	for _, fd := range fds {
		if flags&_O_CLOEXEC != 0 {
			if _, err := fcntl(fd, _F_SETFD, _FD_CLOEXEC); err != 0 {
				closefd(fds[0])
				closefd(fds[1])
				return err
			}
		}
		if flags&_O_NONBLOCK != 0 {
			current, err := fcntl(fd, _F_GETFL, 0)
			if err != 0 {
				closefd(fds[0])
				closefd(fds[1])
				return err
			}
			if _, err = fcntl(fd, _F_SETFL, current|_O_NONBLOCK); err != 0 {
				closefd(fds[0])
				closefd(fds[1])
				return err
			}
		}
	}
	return 0
}
