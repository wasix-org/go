// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package syscall

import "unsafe"

//go:linkname runtime_libcSP runtime.libcSP
func runtime_libcSP() *uintptr

//go:wasmimport libc __errno_location
func libcErrnoLocation(csp *uintptr) *int32

//go:wasmimport libc read
func libcRead(csp *uintptr, fd int32, p unsafe.Pointer, n uintptr) int32

//go:wasmimport libc write
func libcWrite(csp *uintptr, fd int32, p unsafe.Pointer, n uintptr) int32

//go:wasmimport libc writev
func libcWritev(csp *uintptr, fd int32, iov unsafe.Pointer, count int32) int32

//go:wasmimport libc pread
func libcPread(csp *uintptr, fd int32, p unsafe.Pointer, n uintptr, off int64) int32

//go:wasmimport libc pwrite
func libcPwrite(csp *uintptr, fd int32, p unsafe.Pointer, n uintptr, off int64) int32

//go:wasmimport libc close
func libcClose(csp *uintptr, fd int32) int32

//go:wasmimport libc lseek
func libcLseek(csp *uintptr, fd int32, off int64, whence int32) int64

//go:wasmimport libc fsync
func libcFsync(csp *uintptr, fd int32) int32

//go:wasmimport libc fdatasync
func libcFdatasync(csp *uintptr, fd int32) int32

//go:wasmimport libc ftruncate
func libcFtruncate(csp *uintptr, fd int32, length int64) int32

//go:wasmimport libc truncate
func libcTruncate(csp *uintptr, path *byte, length int64) int32

//go:wasmimport libc __wasilibc_open_nomode
func libcOpen(csp *uintptr, path *byte, flags int32) int32

//go:wasmimport libc openat
func libcOpenat(csp *uintptr, fd int32, path *byte, flags int32, vararg unsafe.Pointer) int32

//go:wasmimport libc fcntl
func libcFcntl(csp *uintptr, fd, cmd int32, vararg unsafe.Pointer) int32

//go:wasmimport libc dup
func libcDup(csp *uintptr, fd int32) int32

//go:wasmimport libc __go_wasix_fd_chdir_v1
func wasixFDChdir(csp *uintptr, fd int32) int32

//go:wasmimport libc pipe
func libcPipe(csp *uintptr, fds *[2]int32) int32

//go:wasmimport libc stat
func libcStat(csp *uintptr, path *byte, st unsafe.Pointer) int32

//go:wasmimport libc lstat
func libcLstat(csp *uintptr, path *byte, st unsafe.Pointer) int32

//go:wasmimport libc fstat
func libcFstat(csp *uintptr, fd int32, st unsafe.Pointer) int32

//go:wasmimport libc fstatat
func libcFstatat(csp *uintptr, fd int32, path *byte, st unsafe.Pointer, flags int32) int32

//go:wasmimport libc chmod
func libcChmod(csp *uintptr, path *byte, mode uint32) int32

//go:wasmimport libc fchmod
func libcFchmod(csp *uintptr, fd int32, mode uint32) int32

//go:wasmimport libc fchmodat
func libcFchmodat(csp *uintptr, fd int32, path *byte, mode uint32, flags int32) int32

//go:wasmimport libc chown
func libcChown(csp *uintptr, path *byte, uid, gid int32) int32

//go:wasmimport libc lchown
func libcLchown(csp *uintptr, path *byte, uid, gid int32) int32

//go:wasmimport libc fchown
func libcFchown(csp *uintptr, fd, uid, gid int32) int32

//go:wasmimport libc fchownat
func libcFchownat(csp *uintptr, fd int32, path *byte, uid, gid, flags int32) int32

//go:wasmimport libc mkdir
func libcMkdir(csp *uintptr, path *byte, mode uint32) int32

//go:wasmimport libc mkdirat
func libcMkdirat(csp *uintptr, fd int32, path *byte, mode uint32) int32

//go:wasmimport libc unlink
func libcUnlink(csp *uintptr, path *byte) int32

//go:wasmimport libc unlinkat
func libcUnlinkat(csp *uintptr, fd int32, path *byte, flags int32) int32

//go:wasmimport libc rmdir
func libcRmdir(csp *uintptr, path *byte) int32

//go:wasmimport libc rename
func libcRename(csp *uintptr, oldpath, newpath *byte) int32

//go:wasmimport libc renameat
func libcRenameat(csp *uintptr, oldfd int32, oldpath *byte, newfd int32, newpath *byte) int32

//go:wasmimport libc link
func libcLink(csp *uintptr, oldpath, newpath *byte) int32

//go:wasmimport libc linkat
func libcLinkat(csp *uintptr, oldfd int32, oldpath *byte, newfd int32, newpath *byte, flags int32) int32

//go:wasmimport libc symlink
func libcSymlink(csp *uintptr, target, linkpath *byte) int32

//go:wasmimport libc symlinkat
func libcSymlinkat(csp *uintptr, target *byte, fd int32, linkpath *byte) int32

//go:wasmimport libc readlink
func libcReadlink(csp *uintptr, path *byte, buf unsafe.Pointer, size uintptr) int32

//go:wasmimport libc readlinkat
func libcReadlinkat(csp *uintptr, fd int32, path *byte, buf unsafe.Pointer, size uintptr) int32

//go:wasmimport libc access
func libcAccess(csp *uintptr, path *byte, mode int32) int32

//go:wasmimport libc faccessat
func libcFaccessat(csp *uintptr, fd int32, path *byte, mode uint32, flags int32) int32

//go:wasmimport libc chdir
func libcChdir(csp *uintptr, path *byte) int32

//go:wasmimport libc chdir_legacy
func libcChdirLegacy(csp *uintptr, path *byte) int32

//go:wasmimport libc getcwd
func libcGetcwd(csp *uintptr, buf unsafe.Pointer, size uintptr) unsafe.Pointer

//go:wasmimport libc umask
func libcUmask(csp *uintptr, mask uint32) uint32

//go:wasmimport libc utimensat
func libcUtimensat(csp *uintptr, fd int32, path *byte, times unsafe.Pointer, flags int32) int32

//go:wasmimport libc futimens
func libcFutimens(csp *uintptr, fd int32, times unsafe.Pointer) int32

//go:wasmimport libc fdopendir
func libcFdopendir(csp *uintptr, fd int32) unsafe.Pointer

//go:wasmimport libc readdir
func libcReaddir(csp *uintptr, dir unsafe.Pointer) unsafe.Pointer

//go:wasmimport libc closedir
func libcClosedir(csp *uintptr, dir unsafe.Pointer) int32

//go:wasmimport libc socket
func libcSocket(csp *uintptr, domain, typ, proto int32) int32

//go:wasmimport libc socketpair
func libcSocketpair(csp *uintptr, domain, typ, proto int32, fds *[2]int32) int32

//go:wasmimport libc bind
func libcBind(csp *uintptr, fd int32, addr unsafe.Pointer, addrlen uint32) int32

//go:wasmimport libc connect
func libcConnect(csp *uintptr, fd int32, addr unsafe.Pointer, addrlen uint32) int32

//go:wasmimport libc listen
func libcListen(csp *uintptr, fd, backlog int32) int32

//go:wasmimport libc accept
func libcAccept(csp *uintptr, fd int32, addr unsafe.Pointer, addrlen *uint32) int32

//go:wasmimport libc accept4
func libcAccept4(csp *uintptr, fd int32, addr unsafe.Pointer, addrlen *uint32, flags int32) int32

//go:wasmimport libc getsockname
func libcGetsockname(csp *uintptr, fd int32, addr unsafe.Pointer, addrlen *uint32) int32

//go:wasmimport libc getpeername
func libcGetpeername(csp *uintptr, fd int32, addr unsafe.Pointer, addrlen *uint32) int32

//go:wasmimport libc recvfrom
func libcRecvfrom(csp *uintptr, fd int32, buf unsafe.Pointer, size uintptr, flags int32, addr unsafe.Pointer, addrlen *uint32) int32

//go:wasmimport libc sendto
func libcSendto(csp *uintptr, fd int32, buf unsafe.Pointer, size uintptr, flags int32, addr unsafe.Pointer, addrlen uint32) int32

//go:wasmimport libc recvmsg
func libcRecvmsg(csp *uintptr, fd int32, msg unsafe.Pointer, flags int32) int32

//go:wasmimport libc sendmsg
func libcSendmsg(csp *uintptr, fd int32, msg unsafe.Pointer, flags int32) int32

//go:wasmimport libc getsockopt
func libcGetsockopt(csp *uintptr, fd, level, opt int32, value unsafe.Pointer, size *uint32) int32

//go:wasmimport libc __wasi_sock_get_opt_size
func libcSockGetOptSize(csp *uintptr, fd, opt int32, value *uint64) int32

//go:wasmimport libc setsockopt
func libcSetsockopt(csp *uintptr, fd, level, opt int32, value unsafe.Pointer, size uint32) int32

//go:wasmimport libc shutdown
func libcShutdown(csp *uintptr, fd, how int32) int32

//go:wasmimport libc sendfile
func libcSendfile(csp *uintptr, outfd, infd int32, offset *int64, count uintptr) int32

//go:wasmimport libc gettimeofday
func libcGettimeofday(csp *uintptr, tv, tz unsafe.Pointer) int32

//go:wasmimport libc getpid
func libcGetpid(csp *uintptr) int32

//go:wasmimport libc getppid
func libcGetppid(csp *uintptr) int32

//go:wasmimport libc getpgid
func libcGetpgid(csp *uintptr, pid int32) int32

//go:wasmimport libc getpgrp
func libcGetpgrp(csp *uintptr) int32

//go:wasmimport libc tcgetpgrp
func libcTcgetpgrp(csp *uintptr, fd int32) int32

//go:wasmimport libc tcsetpgrp
func libcTcsetpgrp(csp *uintptr, fd, pgrp int32) int32

//go:wasmimport libc getuid
func libcGetuid(csp *uintptr) uint32

//go:wasmimport libc geteuid
func libcGeteuid(csp *uintptr) uint32

//go:wasmimport libc getgid
func libcGetgid(csp *uintptr) uint32

//go:wasmimport libc getegid
func libcGetegid(csp *uintptr) uint32

//go:wasmimport libc gethostname
func libcGethostname(csp *uintptr, name unsafe.Pointer, size uintptr) int32

//go:wasmimport libc kill
func libcKill(csp *uintptr, pid, sig int32) int32

//go:wasmimport libc waitpid
func libcWaitpid(csp *uintptr, pid int32, status *int32, options int32) int32

//go:wasmimport libc getrlimit
func libcGetrlimit(csp *uintptr, resource int32, limit unsafe.Pointer) int32

//go:wasmimport libc setrlimit
func libcSetrlimit(csp *uintptr, resource int32, limit unsafe.Pointer) int32

//go:wasmimport libc execve
func libcExecve(csp *uintptr, path *byte, argv, envv unsafe.Pointer) int32

//go:wasmimport libc sigaction
func libcSigaction(csp *uintptr, sig int32, action, old unsafe.Pointer) int32

//go:wasmimport libc sigprocmask
func libcSigprocmask(csp *uintptr, how int32, set, old unsafe.Pointer) int32

//go:wasmimport libc pthread_sigmask
func libcPthreadSigmask(csp *uintptr, how int32, set, old unsafe.Pointer) int32

//go:wasmimport libc mmap
func libcMmap(csp *uintptr, addr unsafe.Pointer, length uintptr, prot, flags, fd int32, offset int64) unsafe.Pointer

//go:wasmimport libc munmap
func libcMunmap(csp *uintptr, addr unsafe.Pointer, length uintptr) int32

//go:wasmimport libc msync
func libcMsync(csp *uintptr, addr unsafe.Pointer, length uintptr, flags int32) int32

// POSIX spawn calls return an errno value directly.
//
//go:wasmimport libc posix_spawn
func libcPosixSpawn(csp *uintptr, pid *int32, path *byte, actions, attr, argv, envv unsafe.Pointer) int32

//go:wasmimport libc posix_spawn_file_actions_init
func libcSpawnActionsInit(csp *uintptr, actions unsafe.Pointer) int32

//go:wasmimport libc posix_spawn_file_actions_destroy
func libcSpawnActionsDestroy(csp *uintptr, actions unsafe.Pointer) int32

//go:wasmimport libc posix_spawn_file_actions_addclose
func libcSpawnActionsAddclose(csp *uintptr, actions unsafe.Pointer, fd int32) int32

//go:wasmimport libc posix_spawn_file_actions_adddup2
func libcSpawnActionsAdddup2(csp *uintptr, actions unsafe.Pointer, oldfd, newfd int32) int32

//go:wasmimport libc posix_spawn_file_actions_addchdir_np
func libcSpawnActionsAddchdir(csp *uintptr, actions unsafe.Pointer, path *byte) int32

//go:wasmimport libc posix_spawnattr_init
func libcSpawnAttrInit(csp *uintptr, attr unsafe.Pointer) int32

//go:wasmimport libc posix_spawnattr_destroy
func libcSpawnAttrDestroy(csp *uintptr, attr unsafe.Pointer) int32

//go:wasmimport libc posix_spawnattr_setflags
func libcSpawnAttrSetflags(csp *uintptr, attr unsafe.Pointer, flags int32) int32

//go:wasmimport libc posix_spawnattr_setpgroup
func libcSpawnAttrSetpgroup(csp *uintptr, attr unsafe.Pointer, group int32) int32

func libcErrno() Errno { return Errno(*libcErrnoLocation(runtime_libcSP())) }

func errnoIfMinusOne(result int32) error {
	if result == -1 {
		return errnoErr(libcErrno())
	}
	return nil
}
