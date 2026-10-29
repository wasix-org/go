// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package runtime

import (
	"internal/abi"
	"internal/runtime/atomic"
	"structs"
	"unsafe"
)

type mOS struct {
	thread pthread
	wait   semt
	waitOK atomic.Uint32
}

// wasmMainArgv is called by wasix-libc's weak __main_void adapter, after libc
// has initialized TLS, constructors, signals, argc, and argv.
//
//go:wasmexport __main_argc_argv
//go:nosplit
func wasmMainArgv(c int32, v **byte) int32 {
	argc = c
	argv = v
	setg(&g0)
	rt0_go()
	return 0
}

// wasmMStart is the pthread start routine. wasix-libc owns the native thread
// stack and TLS; the Go runtime only installs the M's g0 before entering mstart.
//
//go:wasmexport goMStart
//go:nosplit

func wasmMStart(arg unsafe.Pointer) unsafe.Pointer {
	mp := (*m)(arg)
	setg(mp.g0)
	libcCallbackSignal(libcSP(), &wasixLibcSignalDispatchName[0])
	mstart()
	return nil
}

//go:linkname wasmMStartABI goMStart
//go:cgo_unsafe_args
func wasmMStartABI(unsafe.Pointer) unsafe.Pointer

func osinit() {
	numCPUStartup = getCPUCount()
	pageSize := libcSysconf(libcSP(), _SC_PAGESIZE)
	if pageSize > 0 {
		physPageSize = uintptr(pageSize)
	}
}

func getCPUCount() int32 {
	n := libcSysconf(libcSP(), _SC_NPROCESSORS_ONLN)
	if n < 1 {
		return 1
	}
	return n
}

func sigpanic() {
	if !canpanic() {
		throw("unexpected signal during runtime execution")
	}
	panicmem()
}

func semacreate(mp *m) {
	if mp.waitOK.Load() != 0 {
		return
	}
	if libcSemInit(libcSP(), &mp.wait, 0, 0) != 0 {
		throw("sem_init")
	}
	mp.waitOK.Store(1)
}

//go:nosplit
func semasleep(ns int64) int32 {
	mp := getg().m
	if ns < 0 {
		for libcSemWait(libcSP(), &mp.wait) != 0 {
			if errno() != _EINTR {
				throw("sem_wait")
			}
		}
		return 0
	}

	var deadline timespec
	if libcClockGettime(libcSP(), _CLOCK_REALTIME, &deadline) != 0 {
		return -1
	}
	deadline.tv_sec += ns / 1e9
	deadline.tv_nsec += int32(ns % 1e9)
	if deadline.tv_nsec >= 1e9 {
		deadline.tv_sec++
		deadline.tv_nsec -= 1e9
	}
	for libcSemTimedwait(libcSP(), &mp.wait, &deadline) != 0 {
		switch errno() {
		case _EINTR:
			continue
		case _EAGAIN, _ETIMEDOUT:
			return -1
		default:
			throw("sem_timedwait")
		}
	}
	return 0
}

//go:nosplit
func semawakeup(mp *m) {
	if libcSemPost(libcSP(), &mp.wait) != 0 {
		throw("sem_post")
	}
}

//go:nowritebarrierrec
func newosproc(mp *m) {
	var attr pthreadattr
	if libcPthreadAttrInit(libcSP(), &attr) != 0 {
		throw("pthread_attr_init")
	}

	var stacksize uintptr
	if libcPthreadAttrGetstacksize(libcSP(), &attr, &stacksize) != 0 {
		libcPthreadAttrDestroy(libcSP(), &attr)
		throw("pthread_attr_getstacksize")
	}
	minimum := uintptr(1 << 20)
	if stacksize < minimum {
		stacksize = minimum
		if libcPthreadAttrSetstacksize(libcSP(), &attr, stacksize) != 0 {
			libcPthreadAttrDestroy(libcSP(), &attr)
			throw("pthread_attr_setstacksize")
		}
	}
	mp.g0.stack.hi = stacksize

	if libcPthreadAttrSetdetachstate(libcSP(), &attr, _PTHREAD_CREATE_DETACHED) != 0 {
		libcPthreadAttrDestroy(libcSP(), &attr)
		throw("pthread_attr_setdetachstate")
	}
	start, ok := wasmPCToTableSlot(abi.FuncPCABI0(wasmMStartABI))
	if !ok {
		libcPthreadAttrDestroy(libcSP(), &attr)
		throw("runtime: missing goMStart table slot")
	}
	err := retryOnEAGAIN(func() int32 {
		return libcPthreadCreate(libcSP(), &mp.thread, &attr, start, unsafe.Pointer(mp))
	})
	libcPthreadAttrDestroy(libcSP(), &attr)
	if err != 0 {
		writeErrStr(failthreadcreate)
		throw("newosproc")
	}
}

func newosproc0(stacksize uintptr, fn unsafe.Pointer) {
	throw("bad newosproc0")
}

//go:nosplit
func osyield() {
	libcSchedYield(libcSP())
}

//go:nosplit
func osyield_no_g() {
	libcSchedYield(nil)
}

//go:nosplit
func usleep_no_g(usec uint32) {
	t := timespec{tv_sec: int64(usec / 1e6), tv_nsec: int32(usec%1e6) * 1e3}
	libcNanosleep(nil, &t, nil)
}

func usleep(usec uint32) {
	t := timespec{tv_sec: int64(usec / 1e6), tv_nsec: int32(usec%1e6) * 1e3}
	libcNanosleep(libcSP(), &t, nil)
}

func goenvs() {
	envp := libcGetEnviron(libcSP())
	n := int32(0)
	for argv_index(envp, n) != nil {
		n++
	}
	envs = make([]string, n)
	for i := int32(0); i < n; i++ {
		envs[i] = gostring(argv_index(envp, i))
	}
}

func sysargs(int32, **byte) {}

//go:nosplit
func write1(fd uintptr, p unsafe.Pointer, n int32) int32 {
	return libcIOResult(libcWrite(libcSP(), int32(fd), p, uintptr(n)))
}

//go:nosplit
func read(fd int32, p unsafe.Pointer, n int32) int32 {
	return libcIOResult(libcRead(libcSP(), fd, p, uintptr(n)))
}

func open(name *byte, mode, perm int32) int32 {
	return libcOpen(libcSP(), name, mode)
}

func closefd(fd int32) int32 {
	return libcClose(libcSP(), fd)
}

func fcntl(fd, cmd, arg int32) (ret, err int32) {
	var vararg unsafe.Pointer
	switch cmd {
	case _F_SETFD, _F_SETFL, _F_DUPFD, _F_DUPFD_CLOEXEC:
		vararg = unsafe.Pointer(&arg)
	}
	ret = libcFcntl(libcSP(), fd, cmd, vararg)
	if ret < 0 {
		err = errno()
	}
	return
}

func setNonblock(fd int32) {
	flags, _ := fcntl(fd, _F_GETFL, 0)
	if flags >= 0 {
		fcntl(fd, _F_SETFL, flags|_O_NONBLOCK)
	}
}

func nonblockingPipe() (r, w, err int32) {
	var fds [2]int32
	if libcPipe(libcSP(), &fds) != 0 {
		return -1, -1, errno()
	}
	closeonexec(fds[0])
	closeonexec(fds[1])
	setNonblock(fds[0])
	setNonblock(fds[1])
	return fds[0], fds[1], 0
}

//go:nosplit
func libcIOResult(r int32) int32 {
	if r < 0 {
		return -errno()
	}
	return r
}

func exit(code int32) {
	libcExit(libcSP(), code)
	abort()
}

func readRandom(r []byte) int {
	if len(r) == 0 {
		return 0
	}
	name := []byte("/dev/urandom\x00")
	fd := open(&name[0], _O_RDONLY, 0)
	if fd < 0 {
		return 0
	}
	n := read(fd, unsafe.Pointer(&r[0]), int32(len(r)))
	closefd(fd)
	return int(n)
}

//go:nowritebarrierrec
//go:nosplit
func libpreinit() {}

func mpreinit(mp *m) {
	mp.gsignal = malg(32 * 1024)
	mp.gsignal.m = mp
}

//go:nosplit
func minit() {
	mp := getg().m
	mp.thread = libcPthreadSelf(libcSP())
	mp.procid = uint64(mp.thread)
}

//go:nosplit
func unminit() {}

func mdestroy(mp *m) {
	if mp.waitOK.Load() != 0 {
		libcSemDestroy(libcSP(), &mp.wait)
		mp.waitOK.Store(0)
	}
}

type sigset struct {
	_    structs.HostLayout
	bits [2]uint32
}

type sigactiont struct {
	_        structs.HostLayout
	handler  uintptr
	mask     sigset
	flags    int32
	restorer uintptr
}

func sigsave(mask *sigset) {
	libcPthreadSigmask(libcSP(), _SIG_SETMASK, nil, mask)
}

func msigrestore(mask sigset) {
	libcPthreadSigmask(libcSP(), _SIG_SETMASK, &mask, nil)
}

func sigprocmask(how int32, set, old *sigset) {
	libcPthreadSigmask(libcSP(), how, set, old)
}

func sigdelset(mask *sigset, sig int) {
	if sig > 0 && sig < _NSIG {
		mask.bits[(sig-1)/32] &^= 1 << uint((sig-1)&31)
	}
}

func unblocksig(sig int) {
	if sig <= 0 || sig >= _NSIG {
		return
	}
	var mask sigset
	mask.bits[(sig-1)/32] = 1 << uint((sig-1)&31)
	libcPthreadSigmask(libcSP(), _SIG_UNBLOCK, &mask, nil)
}

func clearSignalHandlers() {}
func sigblock(bool) {
	mask := sigset{}
	for i := range mask.bits {
		mask.bits[i] = ^uint32(0)
	}
	libcPthreadSigmask(libcSP(), _SIG_SETMASK, &mask, nil)
}

var wasixSignalForward [_NSIG]sigactiont
var wasixSignalHandling [_NSIG]atomic.Uint32
var wasixSignalStartup [_NSIG]bool
var wasixSignalIgnoreHandler uintptr
var wasixLibcSignalDispatchName = []byte("__wasm_signal\x00")

//go:wasmexport goSignalHandler
//go:nosplit
func wasmSignalHandler(sig int32) {
	wasmSignalOnG0(sig)
}

func wasmSignalOnG0(sig int32)

func wasmSignalDispatch(sig int32) {
	s := uint32(sig)
	if s == 0 || s >= _NSIG {
		return
	}
	if wasixSignalHandling[s].Load() == 0 {
		libcSigaction(libcSP(), sig, &wasixSignalForward[s], nil)
		libcRaise(libcSP(), sig)
		return
	}
	if sigsend(s) || signal_ignored(s) {
		return
	}
	if sigtable[s].flags&(_SigKill|_SigThrow|_SigPanic) != 0 {
		wasixDieFromSignal(s)
	}
}

//go:linkname wasmSignalHandlerABI goSignalHandler
//go:cgo_unsafe_args
func wasmSignalHandlerABI(int32)

func initsig(bool) {
	wasixSignalIgnoreHandler = wasixFindSignalIgnoreHandler()
	for sig := int32(1); sig < _NSIG; sig++ {
		if sig == _SIGKILL || sig == _SIGSTOP {
			continue
		}
		var action sigactiont
		if libcSigaction(libcSP(), sig, nil, &action) != 0 {
			continue
		}
		wasixSignalForward[sig] = action
		if wasixSignalIgnoreHandler != 0 && action.handler == wasixSignalIgnoreHandler {
			sigInitIgnored(uint32(sig))
		}
		if !wasixInstallGoHandler(uint32(sig)) {
			continue
		}
		wasixSignalStartup[sig] = true
		wasixSignalHandling[sig].Store(1)
		goAction := sigactiont{handler: wasixSignalSlot(), flags: _SA_RESTART}
		if libcSigaction(libcSP(), sig, &goAction, nil) != 0 {
			wasixSignalStartup[sig] = false
			wasixSignalHandling[sig].Store(0)
		}
	}
}

func wasixInstallGoHandler(sig uint32) bool {
	if sig == 0 || sig >= uint32(len(sigtable)) {
		return false
	}
	flags := sigtable[sig].flags
	if flags == 0 || flags&(_SigDefault|_SigSetStack) != 0 {
		return false
	}
	if wasixSignalIgnoreHandler != 0 && (sig == _SIGHUP || sig == _SIGINT) && wasixSignalForward[sig].handler == wasixSignalIgnoreHandler {
		return false
	}
	return true
}

// libc represents SIG_IGN as a function-table entry. Block a valid signal while
// reading that entry, then restore its action and the calling thread's mask.
func wasixFindSignalIgnoreHandler() uintptr {
	var blocked, oldMask sigset
	blocked.bits[(_SIGRTMAX-1)/32] = 1 << uint((_SIGRTMAX-1)&31)
	if libcPthreadSigmask(libcSP(), _SIG_BLOCK, &blocked, &oldMask) != 0 {
		return 0
	}
	var saved, ignored sigactiont
	if libcSigaction(libcSP(), _SIGRTMAX, nil, &saved) != 0 {
		libcPthreadSigmask(libcSP(), _SIG_SETMASK, &oldMask, nil)
		return 0
	}
	if libcWasmSigaction(libcSP(), _SIGRTMAX, _WASIX_DISPOSITION_IGNORE) != 0 {
		libcPthreadSigmask(libcSP(), _SIG_SETMASK, &oldMask, nil)
		return 0
	}
	if libcSigaction(libcSP(), _SIGRTMAX, nil, &ignored) != 0 {
		libcSigaction(libcSP(), _SIGRTMAX, &saved, nil)
		libcPthreadSigmask(libcSP(), _SIG_SETMASK, &oldMask, nil)
		return 0
	}
	libcSigaction(libcSP(), _SIGRTMAX, &saved, nil)
	libcPthreadSigmask(libcSP(), _SIG_SETMASK, &oldMask, nil)
	return ignored.handler
}

func wasixSignalSlot() uintptr {
	pc, ok := wasmPCToTableSlot(abi.FuncPCABI0(wasmSignalHandlerABI))
	if !ok {
		throw("runtime: missing goSignalHandler table slot")
	}
	return pc
}

func sigenable(sig uint32) {
	if sig == 0 || sig >= uint32(len(sigtable)) || sigtable[sig].flags&_SigNotify == 0 {
		return
	}
	if wasixSignalHandling[sig].Load() != 0 {
		return
	}
	var old sigactiont
	if libcSigaction(libcSP(), int32(sig), nil, &old) != 0 {
		return
	}
	wasixSignalForward[sig] = old
	wasixSignalHandling[sig].Store(1)
	action := sigactiont{handler: wasixSignalSlot(), flags: _SA_RESTART}
	if libcSigaction(libcSP(), int32(sig), &action, nil) != 0 {
		wasixSignalHandling[sig].Store(0)
	}
}

func sigdisable(sig uint32) {
	if sig == 0 || sig >= uint32(len(sigtable)) || sigtable[sig].flags&_SigNotify == 0 {
		return
	}
	if wasixSignalStartup[sig] {
		wasixSignalHandling[sig].Store(1)
		action := sigactiont{handler: wasixSignalSlot(), flags: _SA_RESTART}
		libcSigaction(libcSP(), int32(sig), &action, nil)
		return
	}
	libcSigaction(libcSP(), int32(sig), &wasixSignalForward[sig], nil)
	wasixSignalHandling[sig].Store(0)
}

func sigignore(sig uint32) {
	if sig == 0 || sig >= uint32(len(sigtable)) || sigtable[sig].flags&_SigNotify == 0 {
		return
	}
	libcWasmSigaction(libcSP(), int32(sig), _WASIX_DISPOSITION_IGNORE)
	wasixSignalHandling[sig].Store(0)
}

func setProcessCPUProfiler(int32) {}
func setThreadCPUProfiler(int32)  {}
func signame(sig uint32) string {
	if sig >= uint32(len(sigtable)) {
		return ""
	}
	return sigtable[sig].name
}
func crash()                    { abort() }
func getfp() uintptr            { return 0 }
func preemptM(*m)               {}
func exitThread(*atomic.Uint32) { throw("exitThread") }

//go:linkname os_sigpipe os.sigpipe
func os_sigpipe() {
	if signal_ignored(_SIGPIPE) || sigsend(_SIGPIPE) {
		return
	}
	wasixDieFromSignal(_SIGPIPE)
}

func wasixDieFromSignal(sig uint32) {
	wasixSignalHandling[sig].Store(0)
	libcSigaction(libcSP(), int32(sig), &sigactiont{}, nil)
	libcRaise(libcSP(), int32(sig))
}

func signalM(*m, int) {}

const (
	_NSIG                     = 65
	_SIGHUP                   = 1
	_SIGINT                   = 2
	_SIGKILL                  = 9
	_SIGUSR1                  = 10
	_SIGSEGV                  = 11
	_SIGPIPE                  = 13
	_SIGSTOP                  = 19
	_SIGRTMAX                 = 64
	_SIG_BLOCK                = 0
	_SIG_UNBLOCK              = 1
	_SIG_SETMASK              = 2
	_SA_RESTART               = 0x10000000
	_WASIX_DISPOSITION_IGNORE = 1
	preemptMSupported         = false
)

type gsignalStack struct{}

var testSigusr1 func(*g) bool

//go:linkname syscall_now syscall.now
func syscall_now() (sec int64, nsec int32) {
	return walltime()
}

//go:nosplit
func cputicks() int64 {
	return nanotime()
}

//go:nosplit
func walltime() (sec int64, nsec int32) {
	var ts timespec
	if libcClockGettime(libcSP(), _CLOCK_REALTIME, &ts) != 0 {
		return 0, 0
	}
	return ts.tv_sec, ts.tv_nsec
}

//go:nosplit
func nanotime1() int64 {
	var ts timespec
	if libcClockGettime(libcSP(), _CLOCK_MONOTONIC, &ts) != 0 {
		return 0
	}
	return ts.tv_sec*1e9 + int64(ts.tv_nsec)
}
