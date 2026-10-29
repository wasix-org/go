// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package syscall_test

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"
)

func TestWasixRusageLayout(t *testing.T) {
	var usage syscall.Rusage
	if got := unsafe.Sizeof(syscall.Timeval{}); got != 16 {
		t.Errorf("sizeof(Timeval) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(usage); got != 152 {
		t.Errorf("sizeof(Rusage) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(usage.Stime); got != 16 {
		t.Errorf("offsetof(Rusage.Stime) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(usage.Maxrss); got != 32 {
		t.Errorf("offsetof(Rusage.Maxrss) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(usage.X__reserved); got != 88 {
		t.Errorf("offsetof(Rusage.X__reserved) = %d, want 88", got)
	}
	if syscall.RUSAGE_SELF != 1 || syscall.RUSAGE_CHILDREN != 2 {
		t.Fatalf("rusage selectors = (%d, %d), want (1, 2)", syscall.RUSAGE_SELF, syscall.RUSAGE_CHILDREN)
	}
}

func TestWasixGetrusage(t *testing.T) {
	before := syscall.Rusage{Maxrss: -1, Stime: syscall.Timeval{Sec: -1, Usec: -1}}
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &before); err != nil {
		t.Fatal(err)
	}
	checkRusage := func(name string, usage syscall.Rusage) {
		t.Helper()
		if usage.Utime.Sec < 0 {
			t.Errorf("%s Utime.Sec = %d, want nonnegative", name, usage.Utime.Sec)
		}
		if usage.Utime.Usec < 0 || usage.Utime.Usec >= 1e6 {
			t.Errorf("%s Utime.Usec = %d, want [0, 1e6)", name, usage.Utime.Usec)
		}
		want := syscall.Rusage{Utime: usage.Utime}
		if usage != want {
			t.Errorf("%s = %+v, want only Utime populated", name, usage)
		}
	}
	checkRusage("before", before)

	var sink uint64
	for i := uint64(0); i < 100000; i++ {
		sink = sink*1664525 + i + 1013904223
	}
	if sink == 0 {
		t.Fatal("unreachable")
	}

	var after syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &after); err != nil {
		t.Fatal(err)
	}
	checkRusage("after", after)
	beforeMicros := before.Utime.Sec*1e6 + before.Utime.Usec
	afterMicros := after.Utime.Sec*1e6 + after.Utime.Usec
	if afterMicros < beforeMicros {
		t.Fatalf("Getrusage CPU time moved backwards: before=%d after=%d", beforeMicros, afterMicros)
	}
}

func TestWasixGetrusageRejectsUnsupportedSelector(t *testing.T) {
	for _, who := range []int{syscall.RUSAGE_CHILDREN, -1, 0} {
		var usage syscall.Rusage
		if err := syscall.Getrusage(who, &usage); !errors.Is(err, syscall.EINVAL) {
			t.Errorf("Getrusage(%d) error = %v, want EINVAL", who, err)
		}
	}
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, nil); !errors.Is(err, syscall.EFAULT) {
		t.Errorf("Getrusage(RUSAGE_SELF, nil) error = %v, want EFAULT", err)
	}
}

func TestWasixPipe2RejectsUnknownFlags(t *testing.T) {
	var fds [2]int
	if err := syscall.Pipe2(fds[:], 1); err != syscall.Errno(28) {
		t.Fatalf("Pipe2 unknown flags error = %v, want EINVAL", err)
	}
}

func TestWasixWait4(t *testing.T) {
	for _, options := range []int{0, syscall.WNOHANG} {
		usage := syscall.Rusage{Maxrss: -1}
		if _, err := syscall.Wait4(1<<31-1, nil, options, &usage); !errors.Is(err, syscall.ECHILD) {
			t.Errorf("Wait4 nonexistent PID options %#x error = %v, want ECHILD", options, err)
		}
		if usage != (syscall.Rusage{}) {
			t.Errorf("Wait4 nonexistent PID options %#x rusage = %+v, want zero", options, usage)
		}
	}

	executable := "/" + filepath.Base(os.Args[0])
	pid, err := syscall.ForkExec(executable, []string{executable, "-test.run=^$"}, &syscall.ProcAttr{
		Files: []uintptr{0, 1, 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	usage := syscall.Rusage{Maxrss: -1}
	var status syscall.WaitStatus
	got, err := syscall.Wait4(pid, &status, 0, &usage)
	if err != nil {
		t.Fatal(err)
	}
	if got != pid || !status.Exited() || status.ExitStatus() != 0 {
		t.Fatalf("Wait4 = (pid=%d, status=%#x), want pid=%d and exit 0", got, status, pid)
	}
	if usage != (syscall.Rusage{}) {
		t.Fatalf("Wait4 successful child rusage = %+v, want zero", usage)
	}
}

func TestWasixDup2AndDup3(t *testing.T) {
	var pipe [2]int
	if err := syscall.Pipe(pipe[:]); err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(pipe[1])

	const (
		dup2Target = 29
		dup3Target = 30
	)
	if err := syscall.Dup2(pipe[0], dup2Target); err != nil {
		t.Fatal(err)
	}
	var stat syscall.Stat_t
	if err := syscall.Fstat(pipe[0], &stat); err != nil {
		t.Fatalf("Dup2 moved rather than duplicated its source: %v", err)
	}
	if err := syscall.Dup3(dup2Target, dup3Target, syscall.O_CLOEXEC); err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(dup3Target)
	if err := syscall.Close(dup2Target); err != nil {
		t.Fatalf("Dup3 moved rather than duplicated its source: %v", err)
	}
	if err := syscall.Close(pipe[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := syscall.Write(pipe[1], []byte{'x'}); err != nil {
		t.Fatal(err)
	}
	var data [1]byte
	if _, err := syscall.Read(dup3Target, data[:]); err != nil {
		t.Fatal(err)
	}
	if data[0] != 'x' {
		t.Fatalf("read duplicate = %q, want x", data[0])
	}
	if err := syscall.Dup2(dup3Target, dup3Target); err != nil {
		t.Errorf("Dup2 with equal descriptors: %v", err)
	}
	if err := syscall.Dup2(-1, -1); !errors.Is(err, syscall.EBADF) {
		t.Errorf("Dup2 with equal invalid descriptors error = %v, want EBADF", err)
	}
	if err := syscall.Dup3(dup3Target, dup3Target, 0); !errors.Is(err, syscall.EINVAL) {
		t.Errorf("Dup3 with equal descriptors error = %v, want EINVAL", err)
	}
	if err := syscall.Dup3(dup3Target, 31, 1); !errors.Is(err, syscall.EINVAL) {
		t.Errorf("Dup3 with invalid flags error = %v, want EINVAL", err)
	}
}

func TestWasixFchdirUsesDirectoryIdentity(t *testing.T) {
	originalCwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	parent, err := os.MkdirTemp(".", "fchdir-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(originalCwd); err != nil {
			t.Errorf("restore cwd: %v", err)
		}
		if err := os.RemoveAll(parent); err != nil {
			t.Errorf("remove test directory: %v", err)
		}
	}()

	before := filepath.Join(parent, "before")
	after := filepath.Join(parent, "after")
	if err := os.Mkdir(before, 0o700); err != nil {
		t.Fatal(err)
	}
	fd, err := syscall.Open(before, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)
	if err := os.Rename(before, after); err != nil {
		t.Fatal(err)
	}
	wantCwd, err := filepath.Abs(after)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Fchdir(fd); err != nil {
		t.Fatal(err)
	}
	if cwd, err := os.Getwd(); err != nil || cwd != wantCwd {
		t.Fatalf("cwd after renamed directory Fchdir = %q, want %q, error %v", cwd, wantCwd, err)
	}
	if err := os.WriteFile("identity", []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(wantCwd, "identity")); err != nil || string(data) != "ok" {
		t.Fatalf("read through renamed cwd: data=%q error=%v", data, err)
	}
	regular, err := syscall.Open("identity", syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(regular)
	if err := syscall.Fchdir(regular); !errors.Is(err, syscall.ENOTDIR) {
		t.Errorf("Fchdir regular file error = %v, want ENOTDIR", err)
	}
	if err := syscall.Fchdir(1<<31 - 1); !errors.Is(err, syscall.EBADF) {
		t.Errorf("Fchdir namespace anchor error = %v, want EBADF", err)
	}
}

func TestWasixUnixSocketpair(t *testing.T) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])

	if _, err := syscall.Write(fds[0], []byte("x")); err != nil {
		t.Fatal(err)
	}
	var buf [1]byte
	if _, err := syscall.Read(fds[1], buf[:]); err != nil {
		t.Fatal(err)
	}
	if buf[0] != 'x' {
		t.Fatalf("Socketpair read %q, want %q", buf[0], 'x')
	}
}

func TestWasixUnixSocketAddressesUnsupported(t *testing.T) {
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)

	for _, name := range []string{"/tmp/go-wasix.sock", "@go-wasix"} {
		if err := syscall.Bind(fd, &syscall.SockaddrUnix{Name: name}); !errors.Is(err, syscall.ENOTSUP) {
			t.Errorf("Bind SockaddrUnix{Name: %q} error = %v, want ENOTSUP", name, err)
		}
	}
}
