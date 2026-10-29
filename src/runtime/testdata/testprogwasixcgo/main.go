// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package main

/*
#include "helpers.h"
*/
import "C"

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

type threadResult struct {
	tid         uintptr
	tls, errnoV int
}

var callbackCount atomic.Int32

//export goCallback
func goCallback(value C.int) C.int {
	callbackCount.Add(1)
	root := 73
	if !stackGrowthTrace(64, &root) || root != 73 {
		panic("callback stack root")
	}
	runtime.GC()
	return value*2 + 1
}

//go:noinline
func stackGrowthTrace(depth int, root *int) bool {
	var frame [256]byte
	frame[depth%len(frame)] = byte(depth)
	if depth != 0 {
		ok := stackGrowthTrace(depth-1, root)
		return ok && frame[depth%len(frame)] == byte(depth)
	}
	runtime.GC()
	trace := make([]byte, 16<<10)
	return *root == 73 && strings.Contains(string(trace[:runtime.Stack(trace, false)]), "main.stackGrowthTrace")
}

func testLoopSafepoint() {
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)
	var stop atomic.Uint32
	done := make(chan struct{})
	go func() {
		for stop.Load() == 0 {
		}
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	stop.Store(1)
	select {
	case <-done:
	case <-time.After(time.Second):
		panic("tight loop prevented scheduler progress")
	}
}

func pinnedThread(value int, block bool, started chan<- struct{}, done chan<- threadResult) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if got := int(C.set_thread_state(C.int(value))); got != value+100 {
		panic(fmt.Sprintf("set thread state = %d", got))
	}
	started <- struct{}{}
	if block {
		C.block_ms(250)
	}
	done <- threadResult{
		tid:    uintptr(C.thread_id()),
		tls:    int(C.get_thread_value()),
		errnoV: int(C.get_errno_value()),
	}
}

func testThreads() {
	runtime.GOMAXPROCS(2)
	started := make(chan struct{}, 2)
	done := make(chan threadResult, 2)
	go pinnedThread(11, true, started, done)
	<-started

	var progressed atomic.Uint32
	go func() {
		pinnedThread(22, false, started, done)
		progressed.Store(1)
	}()
	<-started
	deadline := time.Now().Add(200 * time.Millisecond)
	for progressed.Load() == 0 && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if progressed.Load() == 0 {
		panic("Go did not progress while C was blocked")
	}
	a, b := <-done, <-done
	if a.tid == b.tid {
		panic("goroutines used one pthread")
	}
	seen := map[int]threadResult{a.tls: a, b.tls: b}
	for value, wantErrno := range map[int]int{11: 111, 22: 122} {
		got, ok := seen[value]
		if !ok || got.errnoV != wantErrno {
			panic(fmt.Sprintf("thread state %d: %+v", value, got))
		}
	}

	var shared uint32
	atomicDone := make(chan struct{}, 2)
	for range 2 {
		go func() {
			for range 1000 {
				C.atomic_add((*C.uint32_t)(&shared), 1)
			}
			atomicDone <- struct{}{}
		}()
	}
	<-atomicDone
	<-atomicDone
	if got := atomic.LoadUint32(&shared); got != 2000 {
		panic(fmt.Sprintf("shared atomic = %d", got))
	}

	root := C.int(73)
	rootDone := make(chan int, 1)
	go func() {
		rootDone <- int(C.block_read(&root, 100))
	}()
	time.Sleep(20 * time.Millisecond)
	runtime.GC()
	if got := <-rootDone; got != 73 {
		panic(fmt.Sprintf("cgo root = %d", got))
	}

	migrationRoot := &struct{ value int }{91}
	migrationIDs := make(map[uintptr]bool)
	for i := 0; i < 10000 && len(migrationIDs) < 2; i++ {
		migrationIDs[uintptr(C.thread_id())] = true
		if migrationRoot.value != 91 {
			panic("migration root changed")
		}
		runtime.Gosched()
	}
	if len(migrationIDs) < 2 {
		panic("goroutine did not migrate between pthreads")
	}
}

func testCallbacks() {
	if got := int(C.call_callback(20)); got != 42 || callbackCount.Load() != 1 {
		panic(fmt.Sprintf("nested callback = %d, count %d", got, callbackCount.Load()))
	}
	if got := int(C.call_foreign_thread(7)); got != 15 || callbackCount.Load() != 2 {
		panic(fmt.Sprintf("foreign callback = %d, count %d", got, callbackCount.Load()))
	}
}

func receiveSignal(ch <-chan os.Signal, want os.Signal, context string) {
	select {
	case got := <-ch:
		if got != want {
			panic(fmt.Sprintf("%s returned %v", context, got))
		}
	case <-time.After(time.Second):
		panic(context + " timed out")
	}
}

func testSignals() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !signal.Ignored(syscall.SIGINT) || C.int_is_ignored() == 0 {
		panic("inherited SIGINT ignore was not preserved")
	}
	ignored := make(chan os.Signal, 1)
	signal.Notify(ignored, syscall.SIGINT)
	C.raise_int()
	C.pump_signals()
	receiveSignal(ignored, syscall.SIGINT, "Notify inherited ignore")
	signal.Stop(ignored)
	if C.int_is_ignored() == 0 {
		panic("Stop did not restore inherited SIGINT ignore")
	}
	C.raise_int()

	if C.inherited_cont_count() != 0 || C.cont_handler_is_inherited() == 0 {
		panic("inherited SIGCONT handler was not preserved at startup")
	}
	first := make(chan os.Signal, 1)
	signal.Notify(first, syscall.SIGCONT)
	C.raise_cont()
	C.pump_signals()
	receiveSignal(first, syscall.SIGCONT, "Notify")

	signal.Stop(first)
	second := make(chan os.Signal, 1)
	signal.Notify(second, syscall.SIGCONT)
	C.raise_cont()
	C.pump_signals()
	receiveSignal(second, syscall.SIGCONT, "Notify after Stop")
	select {
	case got := <-first:
		panic(fmt.Sprintf("stopped channel received %v", got))
	default:
	}
	signal.Stop(second)
	C.raise_cont()
	if C.inherited_cont_count() != 1 {
		panic("Stop did not restore the inherited SIGCONT handler")
	}

	signal.Ignore(syscall.SIGCONT)
	if C.cont_is_ignored() == 0 {
		panic("Ignore did not install SIG_IGN")
	}
	C.raise_cont()
	C.pump_signals()
	time.Sleep(20 * time.Millisecond)
	if C.inherited_cont_count() != 1 {
		panic("ignored SIGCONT reached the inherited handler")
	}
	signal.Reset(syscall.SIGCONT)
	if C.cont_handler_is_inherited() == 0 {
		panic("Reset did not restore the inherited SIGCONT handler")
	}
	C.raise_cont()
	if C.inherited_cont_count() != 2 {
		panic("restored SIGCONT handler did not run")
	}
}

func runSignalMode(mode string) {
	switch mode {
	case "default-signal":
		signal.Reset(syscall.SIGTERM)
		syscall.Kill(syscall.Getpid(), syscall.SIGTERM)
	case "notify-stop-default":
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGTERM)
		signal.Stop(ch)
		syscall.Kill(syscall.Getpid(), syscall.SIGTERM)
	case "sigpipe-default":
		r, w, err := os.Pipe()
		if err != nil {
			panic(err)
		}
		r.Close()
		if err := syscall.Dup2(int(w.Fd()), 1); err != nil {
			panic(err)
		}
		os.Stdout.Write([]byte("broken pipe"))
	default:
		panic("unknown signal mode: " + mode)
	}
}

func testPointerRules() {
	checked := false
	func() {
		inner := 1
		outer := &inner
		defer func() {
			got := recover()
			if got == nil || !strings.Contains(fmt.Sprint(got), "Go pointer to unpinned Go pointer") {
				panic(fmt.Sprintf("pointer check panic = %v", got))
			}
			checked = true
		}()
		C.touch(unsafe.Pointer(&outer))
	}()
	if !checked {
		panic("cgo pointer rule was not checked")
	}
}

func main() {
	if len(os.Args) > 1 {
		runSignalMode(os.Args[1])
		return
	}
	testLoopSafepoint()
	root := 73
	if !stackGrowthTrace(128, &root) || root != 73 {
		panic("stack growth")
	}
	testThreads()
	testCallbacks()
	testPointerRules()
	testSignals()
	fmt.Println("OK")
}
