// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package syscall

import (
	"internal/bytealg"
	"sync"
	"unsafe"
)

var ForkLock sync.RWMutex

func StringSlicePtr(ss []string) []*byte {
	p, err := SlicePtrFromStrings(ss)
	if err != nil {
		panic(err)
	}
	return p
}

func SlicePtrFromStrings(ss []string) ([]*byte, error) {
	n := 0
	for _, s := range ss {
		if bytealg.IndexByteString(s, 0) >= 0 {
			return nil, EINVAL
		}
		n += len(s) + 1
	}
	pointers := make([]*byte, len(ss)+1)
	bytes := make([]byte, n)
	n = 0
	for i, s := range ss {
		pointers[i] = &bytes[n]
		copy(bytes[n:], s)
		n += len(s) + 1
	}
	return pointers, nil
}

func CloseOnExec(fd int) { fcntl(fd, F_SETFD, FD_CLOEXEC) }

func SetNonblock(fd int, nonblocking bool) error {
	flags, err := fcntl(fd, F_GETFL, 0)
	if err != nil {
		return err
	}
	if nonblocking {
		flags |= O_NONBLOCK
	} else {
		flags &^= O_NONBLOCK
	}
	_, err = fcntl(fd, F_SETFL, flags)
	return err
}

type Credential struct {
	Uid         uint32
	Gid         uint32
	Groups      []uint32
	NoSetGroups bool
}

type ProcAttr struct {
	Dir   string
	Env   []string
	Files []uintptr
	Sys   *SysProcAttr
}

type SysProcAttr struct {
	Chroot     string
	Credential *Credential
	Ptrace     bool
	Setsid     bool
	Setpgid    bool
	Setctty    bool
	Noctty     bool
	Ctty       int
	Foreground bool
	Pgid       int
}

type spawnFileActions struct {
	data [19]uint32
}

type spawnAttributes struct {
	data [24]uint32
}

const (
	posixSpawnSetpgroup = 2
	posixSpawnSetsid    = 128
)

func unsupportedProcAttr(sys *SysProcAttr) bool {
	return sys != nil && (sys.Chroot != "" || sys.Credential != nil || sys.Ptrace ||
		sys.Setctty || sys.Noctty || sys.Foreground || (!sys.Setpgid && sys.Pgid != 0))
}

func spawnError(result int32) error {
	if result != 0 {
		return errnoErr(Errno(result))
	}
	return nil
}

func ForkExec(argv0 string, argv []string, attr *ProcAttr) (pid int, err error) {
	if attr == nil {
		attr = new(ProcAttr)
	}
	if unsupportedProcAttr(attr.Sys) {
		return 0, ENOTSUP
	}
	path, err := BytePtrFromString(argv0)
	if err != nil {
		return 0, err
	}
	argvp, err := SlicePtrFromStrings(argv)
	if err != nil {
		return 0, err
	}
	envp, err := SlicePtrFromStrings(attr.Env)
	if err != nil {
		return 0, err
	}
	for _, fd := range attr.Files {
		if fd != ^uintptr(0) && fd > 1<<31-1 {
			return 0, EINVAL
		}
	}

	ForkLock.Lock()
	defer ForkLock.Unlock()

	sources := make([]int32, len(attr.Files))
	temporary := make([]int, 0, len(attr.Files))
	defer func() {
		for _, fd := range temporary {
			libcClose(runtime_libcSP(), int32(fd))
		}
	}()
	for childFD, parentFD := range attr.Files {
		if parentFD == ^uintptr(0) {
			sources[childFD] = -1
			continue
		}
		if int(parentFD) == childFD {
			sources[childFD] = int32(parentFD)
			continue
		}
		fd, err := fcntl(int(parentFD), F_DUPFD_CLOEXEC, len(attr.Files))
		if err != nil {
			return 0, err
		}
		sources[childFD] = int32(fd)
		temporary = append(temporary, fd)
	}

	var actions spawnFileActions
	if err := spawnError(libcSpawnActionsInit(runtime_libcSP(), unsafe.Pointer(&actions))); err != nil {
		return 0, err
	}
	defer libcSpawnActionsDestroy(runtime_libcSP(), unsafe.Pointer(&actions))

	for childFD, sourceFD := range sources {
		var result int32
		if sourceFD == -1 {
			result = libcSpawnActionsAddclose(runtime_libcSP(), unsafe.Pointer(&actions), int32(childFD))
		} else {
			result = libcSpawnActionsAdddup2(runtime_libcSP(), unsafe.Pointer(&actions), sourceFD, int32(childFD))
		}
		if err := spawnError(result); err != nil {
			return 0, err
		}
	}
	for _, fd := range temporary {
		if err := spawnError(libcSpawnActionsAddclose(runtime_libcSP(), unsafe.Pointer(&actions), int32(fd))); err != nil {
			return 0, err
		}
	}
	if attr.Dir != "" {
		dir, err := BytePtrFromString(attr.Dir)
		if err != nil {
			return 0, err
		}
		if err := spawnError(libcSpawnActionsAddchdir(runtime_libcSP(), unsafe.Pointer(&actions), dir)); err != nil {
			return 0, err
		}
	}

	var attributes spawnAttributes
	if err := spawnError(libcSpawnAttrInit(runtime_libcSP(), unsafe.Pointer(&attributes))); err != nil {
		return 0, err
	}
	defer libcSpawnAttrDestroy(runtime_libcSP(), unsafe.Pointer(&attributes))
	if attr.Sys != nil {
		flags := int32(0)
		if attr.Sys.Setpgid {
			flags |= posixSpawnSetpgroup
			if err := spawnError(libcSpawnAttrSetpgroup(runtime_libcSP(), unsafe.Pointer(&attributes), int32(attr.Sys.Pgid))); err != nil {
				return 0, err
			}
		}
		if attr.Sys.Setsid {
			flags |= posixSpawnSetsid
		}
		if flags != 0 {
			if err := spawnError(libcSpawnAttrSetflags(runtime_libcSP(), unsafe.Pointer(&attributes), flags)); err != nil {
				return 0, err
			}
		}
	}

	var child int32
	result := libcPosixSpawn(runtime_libcSP(), &child, path, unsafe.Pointer(&actions), unsafe.Pointer(&attributes), unsafe.Pointer(&argvp[0]), unsafe.Pointer(&envp[0]))
	if err := spawnError(result); err != nil {
		return 0, err
	}
	return int(child), nil
}

func StartProcess(argv0 string, argv []string, attr *ProcAttr) (pid int, handle uintptr, err error) {
	pid, err = ForkExec(argv0, argv, attr)
	return pid, 0, err
}

func runtime_BeforeExec()
func runtime_AfterExec()

func Exec(argv0 string, argv, envv []string) error {
	path, err := BytePtrFromString(argv0)
	if err != nil {
		return err
	}
	argvp, err := SlicePtrFromStrings(argv)
	if err != nil {
		return err
	}
	envp, err := SlicePtrFromStrings(envv)
	if err != nil {
		return err
	}
	runtime_BeforeExec()
	result := libcExecve(runtime_libcSP(), path, unsafe.Pointer(&argvp[0]), unsafe.Pointer(&envp[0]))
	err = errnoIfMinusOne(result)
	runtime_AfterExec()
	return err
}
