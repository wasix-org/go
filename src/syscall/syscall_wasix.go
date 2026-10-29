// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package syscall

import (
	"sync"
	"unsafe"
)

func Syscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func RawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func bytePointer(b []byte) unsafe.Pointer {
	if len(b) == 0 {
		return nil
	}
	return unsafe.Pointer(&b[0])
}

func read(fd int, p []byte) (int, error) {
	r := libcRead(runtime_libcSP(), int32(fd), bytePointer(p), uintptr(len(p)))
	return int(r), errnoIfMinusOne(r)
}

func write(fd int, p []byte) (int, error) {
	r := libcWrite(runtime_libcSP(), int32(fd), bytePointer(p), uintptr(len(p)))
	return int(r), errnoIfMinusOne(r)
}

func writev(fd int, iovecs []Iovec) (uintptr, error) {
	if len(iovecs) == 0 {
		return 0, nil
	}
	r := libcWritev(runtime_libcSP(), int32(fd), unsafe.Pointer(&iovecs[0]), int32(len(iovecs)))
	if r == -1 {
		return ^uintptr(0), errnoErr(libcErrno())
	}
	return uintptr(r), nil
}

func pread(fd int, p []byte, offset int64) (int, error) {
	r := libcPread(runtime_libcSP(), int32(fd), bytePointer(p), uintptr(len(p)), offset)
	return int(r), errnoIfMinusOne(r)
}

func pwrite(fd int, p []byte, offset int64) (int, error) {
	r := libcPwrite(runtime_libcSP(), int32(fd), bytePointer(p), uintptr(len(p)), offset)
	return int(r), errnoIfMinusOne(r)
}

func Close(fd int) error {
	directoryStreams.close(fd)
	return errnoIfMinusOne(libcClose(runtime_libcSP(), int32(fd)))
}

func Open(path string, flags int, perm uint32) (int, error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return -1, err
	}
	r := libcOpen(runtime_libcSP(), p, int32(flags))
	return int(r), errnoIfMinusOne(r)
}

func Openat(dirfd int, path string, flags int, perm uint32) (int, error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return -1, err
	}
	r := libcOpenat(runtime_libcSP(), int32(dirfd), p, int32(flags), nil)
	return int(r), errnoIfMinusOne(r)
}

func Creat(path string, mode uint32) (int, error) { return Open(path, O_WRONLY|O_CREAT|O_TRUNC, mode) }

func Seek(fd int, offset int64, whence int) (int64, error) {
	directoryStreams.close(fd)
	r := libcLseek(runtime_libcSP(), int32(fd), offset, int32(whence))
	if r == -1 {
		return r, errnoErr(libcErrno())
	}
	return r, nil
}

func Fsync(fd int) error     { return errnoIfMinusOne(libcFsync(runtime_libcSP(), int32(fd))) }
func Fdatasync(fd int) error { return errnoIfMinusOne(libcFdatasync(runtime_libcSP(), int32(fd))) }
func Ftruncate(fd int, length int64) error {
	return errnoIfMinusOne(libcFtruncate(runtime_libcSP(), int32(fd), length))
}

func Truncate(path string, length int64) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcTruncate(runtime_libcSP(), p, length))
}

func fcntl(fd, cmd, arg int) (int, error) {
	v := int32(arg)
	r := libcFcntl(runtime_libcSP(), int32(fd), int32(cmd), unsafe.Pointer(&v))
	return int(r), errnoIfMinusOne(r)
}

func FcntlFlock(fd uintptr, cmd int, lk *Flock_t) error { return ENOSYS }

func Dup(fd int) (int, error) {
	r := libcDup(runtime_libcSP(), int32(fd))
	return int(r), errnoIfMinusOne(r)
}

func Dup2(oldfd, newfd int) error {
	if oldfd == newfd {
		_, err := fcntl(oldfd, F_GETFD, 0)
		return err
	}
	return dupTo(oldfd, newfd, false)
}

func Dup3(oldfd, newfd, flags int) error {
	if flags&^O_CLOEXEC != 0 || oldfd == newfd {
		return EINVAL
	}
	return dupTo(oldfd, newfd, flags == O_CLOEXEC)
}

func dupTo(oldfd, newfd int, cloexec bool) error {
	if newfd < 0 {
		return EBADF
	}
	ForkLock.Lock()
	defer ForkLock.Unlock()
	if _, err := fcntl(oldfd, F_GETFD, 0); err != nil {
		return err
	}
	directoryStreams.close(newfd)
	libcClose(runtime_libcSP(), int32(newfd))
	cmd := F_DUPFD
	if cloexec {
		cmd = F_DUPFD_CLOEXEC
	}
	fd, err := fcntl(oldfd, cmd, newfd)
	if err != nil {
		return err
	}
	if fd != newfd {
		libcClose(runtime_libcSP(), int32(fd))
		return EBUSY
	}
	return nil
}

func Pipe(p []int) error { return Pipe2(p, 0) }

//go:noescape
func processCPUTime(sec *int64, nsec *int32) int32
func pipe2(fds *[2]int32, flags int32) int32

func Pipe2(p []int, flags int) error {
	if len(p) != 2 {
		return EINVAL
	}
	var fds [2]int32
	if errno := pipe2(&fds, int32(flags)); errno != 0 {
		return errnoErr(Errno(errno))
	}
	p[0], p[1] = int(fds[0]), int(fds[1])
	return nil
}

func Stat(path string, st *Stat_t) error  { return statPath(path, st, libcStat) }
func Lstat(path string, st *Stat_t) error { return statPath(path, st, libcLstat) }

func statPath(path string, st *Stat_t, fn func(*uintptr, *byte, unsafe.Pointer) int32) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(fn(runtime_libcSP(), p, unsafe.Pointer(st)))
}

func Fstat(fd int, st *Stat_t) error {
	return errnoIfMinusOne(libcFstat(runtime_libcSP(), int32(fd), unsafe.Pointer(st)))
}

func Fstatat(dirfd int, path string, st *Stat_t, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcFstatat(runtime_libcSP(), int32(dirfd), p, unsafe.Pointer(st), int32(flags)))
}

func Chmod(path string, mode uint32) error { return modePath(path, mode, libcChmod) }
func Mkdir(path string, mode uint32) error { return modePath(path, mode, libcMkdir) }

func modePath(path string, mode uint32, fn func(*uintptr, *byte, uint32) int32) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(fn(runtime_libcSP(), p, mode))
}

func Fchmod(fd int, mode uint32) error {
	return errnoIfMinusOne(libcFchmod(runtime_libcSP(), int32(fd), mode))
}

func Fchmodat(dirfd int, path string, mode uint32, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcFchmodat(runtime_libcSP(), int32(dirfd), p, mode, int32(flags)))
}

func Chown(path string, uid, gid int) error  { return chownPath(path, uid, gid, libcChown) }
func Lchown(path string, uid, gid int) error { return chownPath(path, uid, gid, libcLchown) }

func chownPath(path string, uid, gid int, fn func(*uintptr, *byte, int32, int32) int32) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(fn(runtime_libcSP(), p, int32(uid), int32(gid)))
}

func Fchown(fd, uid, gid int) error {
	return errnoIfMinusOne(libcFchown(runtime_libcSP(), int32(fd), int32(uid), int32(gid)))
}

func Fchownat(dirfd int, path string, uid, gid, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcFchownat(runtime_libcSP(), int32(dirfd), p, int32(uid), int32(gid), int32(flags)))
}

func Mkdirat(dirfd int, path string, mode uint32) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcMkdirat(runtime_libcSP(), int32(dirfd), p, mode))
}

func Unlink(path string) error { return onePath(path, libcUnlink) }
func Rmdir(path string) error  { return onePath(path, libcRmdir) }
func Chdir(path string) error  { return onePath(path, libcChdir) }

func onePath(path string, fn func(*uintptr, *byte) int32) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(fn(runtime_libcSP(), p))
}

func Unlinkat(dirfd int, path string, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcUnlinkat(runtime_libcSP(), int32(dirfd), p, int32(flags)))
}

func Rename(oldpath, newpath string) error  { return twoPaths(oldpath, newpath, libcRename) }
func Link(oldpath, newpath string) error    { return twoPaths(oldpath, newpath, libcLink) }
func Symlink(oldpath, newpath string) error { return twoPaths(oldpath, newpath, libcSymlink) }

func twoPaths(oldpath, newpath string, fn func(*uintptr, *byte, *byte) int32) error {
	op, err := BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	np, err := BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(fn(runtime_libcSP(), op, np))
}

func Renameat(oldfd int, oldpath string, newfd int, newpath string) error {
	op, np, err := pathPair(oldpath, newpath)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcRenameat(runtime_libcSP(), int32(oldfd), op, int32(newfd), np))
}

func Linkat(oldfd int, oldpath string, newfd int, newpath string, flags int) error {
	op, np, err := pathPair(oldpath, newpath)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcLinkat(runtime_libcSP(), int32(oldfd), op, int32(newfd), np, int32(flags)))
}

func Symlinkat(oldpath string, newfd int, newpath string) error {
	op, np, err := pathPair(oldpath, newpath)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcSymlinkat(runtime_libcSP(), op, int32(newfd), np))
}

func pathPair(a, b string) (*byte, *byte, error) {
	ap, err := BytePtrFromString(a)
	if err != nil {
		return nil, nil, err
	}
	bp, err := BytePtrFromString(b)
	return ap, bp, err
}

func Readlink(path string, buf []byte) (int, error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return 0, err
	}
	r := libcReadlink(runtime_libcSP(), p, bytePointer(buf), uintptr(len(buf)))
	return int(r), errnoIfMinusOne(r)
}

func Readlinkat(dirfd int, path string, buf []byte) (int, error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return 0, err
	}
	r := libcReadlinkat(runtime_libcSP(), int32(dirfd), p, bytePointer(buf), uintptr(len(buf)))
	return int(r), errnoIfMinusOne(r)
}

func Access(path string, mode uint32) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcAccess(runtime_libcSP(), p, int32(mode)))
}

func Faccessat(dirfd int, path string, mode uint32, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcFaccessat(runtime_libcSP(), int32(dirfd), p, mode, int32(flags)))
}

const ImplementsGetwd = true

func Getwd() (string, error) {
	buf := make([]byte, PathMax)
	if libcGetcwd(runtime_libcSP(), unsafe.Pointer(&buf[0]), uintptr(len(buf))) == nil {
		return "", errnoErr(libcErrno())
	}
	return string(buf[:clen(buf)]), nil
}

func Getcwd(buf []byte) (int, error) {
	if len(buf) == 0 {
		return 0, EINVAL
	}
	if libcGetcwd(runtime_libcSP(), unsafe.Pointer(&buf[0]), uintptr(len(buf))) == nil {
		return 0, errnoErr(libcErrno())
	}
	n := clen(buf)
	if n < len(buf) {
		n++
	}
	return n, nil
}

func Fchdir(fd int) error {
	if errno := wasixFDChdir(runtime_libcSP(), int32(fd)); errno != 0 {
		return errnoErr(Errno(errno))
	}
	cwd, err := Getwd()
	if err != nil {
		return err
	}
	path, err := BytePtrFromString(cwd)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcChdirLegacy(runtime_libcSP(), path))
}

func Umask(mask int) int { return int(libcUmask(runtime_libcSP(), uint32(mask))) }

func Utimensat(dirfd int, path string, times *[2]Timespec, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	return errnoIfMinusOne(libcUtimensat(runtime_libcSP(), int32(dirfd), p, unsafe.Pointer(times), int32(flags)))
}

func utimensat(dirfd int, path string, times *[2]Timespec, flags int) error {
	return Utimensat(dirfd, path, times, flags)
}

func UtimesNano(path string, times []Timespec) error {
	if len(times) != 2 {
		return EINVAL
	}
	a := (*[2]Timespec)(unsafe.Pointer(&times[0]))
	return Utimensat(AT_FDCWD, path, a, 0)
}

func Utimes(path string, tv []Timeval) error {
	if len(tv) != 2 {
		return EINVAL
	}
	ts := [2]Timespec{setTimespec(tv[0].Sec, tv[0].Usec*1000), setTimespec(tv[1].Sec, tv[1].Usec*1000)}
	return Utimensat(AT_FDCWD, path, &ts, 0)
}

func Futimes(fd int, tv []Timeval) error {
	if len(tv) != 2 {
		return EINVAL
	}
	ts := [2]Timespec{setTimespec(tv[0].Sec, tv[0].Usec*1000), setTimespec(tv[1].Sec, tv[1].Usec*1000)}
	return errnoIfMinusOne(libcFutimens(runtime_libcSP(), int32(fd), unsafe.Pointer(&ts)))
}

func Gettimeofday(tv *Timeval) error {
	return errnoIfMinusOne(libcGettimeofday(runtime_libcSP(), unsafe.Pointer(tv), nil))
}
func Getpid() int  { return int(libcGetpid(runtime_libcSP())) }
func Getppid() int { return int(libcGetppid(runtime_libcSP())) }
func Getpgrp() int { return int(libcGetpgrp(runtime_libcSP())) }
func Getpgid(pid int) (int, error) {
	r := libcGetpgid(runtime_libcSP(), int32(pid))
	return int(r), errnoIfMinusOne(r)
}
func Tcgetpgrp(fd int) (int32, error) {
	r := libcTcgetpgrp(runtime_libcSP(), int32(fd))
	return r, errnoIfMinusOne(r)
}
func Tcsetpgrp(fd int, pgrp int32) error {
	return errnoIfMinusOne(libcTcsetpgrp(runtime_libcSP(), int32(fd), pgrp))
}
func Getuid() int  { return int(libcGetuid(runtime_libcSP())) }
func Geteuid() int { return int(libcGeteuid(runtime_libcSP())) }
func Getgid() int  { return int(libcGetgid(runtime_libcSP())) }
func Getegid() int { return int(libcGetegid(runtime_libcSP())) }

func Getgroups() ([]int, error) {
	return nil, ENOSYS
}

func Getpriority(which, who int) (int, error)    { return 0, ENOSYS }
func Setpriority(which, who, priority int) error { return ENOSYS }

func Gethostname(buf []byte) error {
	if len(buf) == 0 {
		return EINVAL
	}
	return errnoIfMinusOne(libcGethostname(runtime_libcSP(), unsafe.Pointer(&buf[0]), uintptr(len(buf))))
}

func Kill(pid int, sig Signal) error {
	return errnoIfMinusOne(libcKill(runtime_libcSP(), int32(pid), int32(sig)))
}

func Getrusage(who int, usage *Rusage) error {
	if who != RUSAGE_SELF {
		return EINVAL
	}
	if usage == nil {
		return EFAULT
	}

	// WASIX exposes total process CPU time but not a user/system split.
	*usage = Rusage{}
	var nsec int32
	if errno := processCPUTime(&usage.Utime.Sec, &nsec); errno != 0 {
		return errnoErr(Errno(errno))
	}
	n := int64(nsec)
	usage.Utime.Sec += n / 1e9
	n %= 1e9
	if n < 0 {
		usage.Utime.Sec--
		n += 1e9
	}
	usage.Utime.Usec = n / 1e3
	return nil
}

func Getrlimit(resource int, rlim *Rlimit) error {
	return errnoIfMinusOne(libcGetrlimit(runtime_libcSP(), int32(resource), unsafe.Pointer(rlim)))
}

func setrlimit(resource int, rlim *Rlimit) error {
	return errnoIfMinusOne(libcSetrlimit(runtime_libcSP(), int32(resource), unsafe.Pointer(rlim)))
}

func Sigaction(sig Signal, action, old *Sigaction_t) error {
	return errnoIfMinusOne(libcSigaction(runtime_libcSP(), int32(sig), unsafe.Pointer(action), unsafe.Pointer(old)))
}

func Sigprocmask(how int, set, old *Sigset_t) error {
	return errnoIfMinusOne(libcSigprocmask(runtime_libcSP(), int32(how), unsafe.Pointer(set), unsafe.Pointer(old)))
}

func PthreadSigmask(how int, set, old *Sigset_t) error {
	r := libcPthreadSigmask(runtime_libcSP(), int32(how), unsafe.Pointer(set), unsafe.Pointer(old))
	if r != 0 {
		return errnoErr(Errno(r))
	}
	return nil
}

func (w WaitStatus) Exited() bool    { return w&0x7f == 0 }
func (w WaitStatus) Signaled() bool  { return (w&0x7f)-1 < 0x7e }
func (w WaitStatus) Stopped() bool   { return w&0xff == 0x7f }
func (w WaitStatus) Continued() bool { return w == 0xffff }
func (w WaitStatus) CoreDump() bool  { return w&0x80 != 0 }
func (w WaitStatus) ExitStatus() int {
	if !w.Exited() {
		return -1
	}
	return int(w>>8) & 0xff
}
func (w WaitStatus) Signal() Signal {
	if !w.Signaled() {
		return -1
	}
	return Signal(w & 0x7f)
}
func (w WaitStatus) StopSignal() Signal {
	if !w.Stopped() {
		return -1
	}
	return Signal(w>>8) & 0xff
}
func (w WaitStatus) TrapCause() int {
	if w.StopSignal() != SIGTRAP {
		return -1
	}
	return int(w >> 16)
}

func Wait4(pid int, status *WaitStatus, options int, usage *Rusage) (int, error) {
	var s int32
	// WASIX does not expose child resource accounting through wait4.
	if usage != nil {
		*usage = Rusage{}
	}
	r := libcWaitpid(runtime_libcSP(), int32(pid), &s, int32(options))
	if r == -1 {
		return -1, errnoErr(libcErrno())
	}
	if status != nil {
		*status = WaitStatus(uint32(s))
	}
	return int(r), nil
}

type libcDirent struct {
	Ino  uint64
	Type uint8
}

type directoryStream struct {
	dir     unsafe.Pointer
	cookie  int64
	pending []byte
}

type directoryStreamTable struct {
	sync.Mutex
	m map[int]*directoryStream
}

var directoryStreams = directoryStreamTable{m: make(map[int]*directoryStream)}

func (d *directoryStreamTable) close(fd int) {
	d.Lock()
	s := d.m[fd]
	delete(d.m, fd)
	d.Unlock()
	if s != nil {
		libcClosedir(runtime_libcSP(), s.dir)
	}
}

func ReadDirent(fd int, buf []byte) (int, error) {
	directoryStreams.Lock()
	defer directoryStreams.Unlock()
	s := directoryStreams.m[fd]
	if s == nil {
		dupfd := libcDup(runtime_libcSP(), int32(fd))
		if dupfd == -1 {
			return 0, errnoErr(libcErrno())
		}
		dir := libcFdopendir(runtime_libcSP(), dupfd)
		if dir == nil {
			libcClose(runtime_libcSP(), dupfd)
			return 0, errnoErr(libcErrno())
		}
		s = &directoryStream{dir: dir}
		directoryStreams.m[fd] = s
	}
	n := 0
	if len(s.pending) != 0 {
		if len(s.pending) > len(buf) {
			return 0, nil
		}
		n = copy(buf, s.pending)
		s.pending = nil
	}
	for len(buf)-n >= 24 {
		*libcErrnoLocation(runtime_libcSP()) = 0
		p := libcReaddir(runtime_libcSP(), s.dir)
		if p == nil {
			if e := libcErrno(); e != 0 {
				return n, errnoErr(e)
			}
			break
		}
		entry := (*libcDirent)(p)
		namep := (*[256]byte)(unsafe.Pointer(uintptr(p) + 9))
		namelen := 0
		for namelen < len(namep) && namep[namelen] != 0 {
			namelen++
		}
		reclen := (int(unsafe.Offsetof(Dirent{}.Name)) + namelen + 1 + 7) &^ 7
		var out Dirent
		out.Ino = entry.Ino
		out.Off = s.cookie + 1
		out.Reclen = uint16(reclen)
		out.Type = entry.Type
		for i := 0; i < namelen; i++ {
			out.Name[i] = int8(namep[i])
		}
		record := unsafe.Slice((*byte)(unsafe.Pointer(&out)), reclen)
		s.cookie++
		if reclen > len(buf)-n {
			s.pending = append(s.pending[:0], record...)
			break
		}
		copy(buf[n:n+reclen], record)
		n += reclen
	}
	return n, nil
}

func direntIno(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Ino), unsafe.Sizeof(Dirent{}.Ino))
}
func direntReclen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Reclen), unsafe.Sizeof(Dirent{}.Reclen))
}
func direntNamlen(buf []byte) (uint64, bool) {
	reclen, ok := direntReclen(buf)
	if !ok || reclen < uint64(unsafe.Offsetof(Dirent{}.Name))+1 {
		return 0, false
	}
	n := clen(buf[unsafe.Offsetof(Dirent{}.Name):reclen])
	return uint64(n), true
}

func mmap(addr, length uintptr, prot, flags, fd int, offset int64) (uintptr, error) {
	if prot == PROT_NONE {
		return 0, ENOTSUP
	}
	p := libcMmap(runtime_libcSP(), unsafe.Pointer(addr), length, int32(prot), int32(flags), int32(fd), offset)
	if uintptr(p) == ^uintptr(0) {
		return 0, errnoErr(libcErrno())
	}
	return uintptr(p), nil
}

func munmap(addr, length uintptr) error {
	return errnoIfMinusOne(libcMunmap(runtime_libcSP(), unsafe.Pointer(addr), length))
}

var mapper = &mmapper{active: make(map[*byte][]byte), mmap: mmap, munmap: munmap}

func Mmap(fd int, offset int64, length int, prot int, flags int) ([]byte, error) {
	return mapper.Mmap(fd, offset, length, prot, flags)
}
func Munmap(b []byte) error { return mapper.Munmap(b) }
func Msync(b []byte, flags int) error {
	if len(b) == 0 {
		return EINVAL
	}
	return errnoIfMinusOne(libcMsync(runtime_libcSP(), unsafe.Pointer(&b[0]), uintptr(len(b)), int32(flags)))
}

func Sysctl(key string) (string, error) {
	if key == "kern.hostname" {
		buf := make([]byte, 256)
		if err := Gethostname(buf); err != nil {
			return "", err
		}
		return string(buf[:clen(buf)]), nil
	}
	return "", ENOSYS
}

func Mkfifo(path string, mode uint32) error { return ENOSYS }
