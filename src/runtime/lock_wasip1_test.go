// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime_test

import (
	"runtime"
	"testing"
	"time"
)

func TestNoteWakeupBeforeSleep(t *testing.T) {
	n := new(runtime.Note)
	for range 3 {
		n.Clear()
		n.Wakeup()
		// Every sleep after a wakeup returns immediately.
		for _, ns := range []int64{-1, -1, 0, int64(time.Hour)} {
			if !n.Sleep(ns) {
				t.Fatalf("Sleep(%d) = false after Wakeup, want true", ns)
			}
		}
	}
}

func TestNoteTimeout(t *testing.T) {
	n := new(runtime.Note)
	n.Clear()
	const timeout = 10 * time.Millisecond
	start := time.Now()
	if n.Sleep(int64(timeout)) {
		t.Fatal("Sleep = true without Wakeup, want false")
	}
	if d := time.Since(start); d < timeout {
		t.Errorf("Sleep returned after %v, want at least %v", d, timeout)
	}
	// A timed out note can still be woken and slept on.
	time.AfterFunc(timeout, n.Wakeup)
	if !n.Sleep(-1) {
		t.Fatal("Sleep = false after Wakeup, want true")
	}
}

// Several notes have sleepers at the same time, across garbage collections,
// and each wakeup resumes only its own sleeper.
func TestNoteManySleepers(t *testing.T) {
	const count = 10
	notes := make([]runtime.Note, count)
	woken := make(chan int, count)
	for round := range 3 {
		for i := range notes {
			notes[i].Clear()
			go func() {
				// Only this goroutine's stack refers to p.
				p := new([1024]int)
				p[1023] = i
				notes[i].Sleep(-1)
				woken <- p[1023]
			}()
		}
		for range 10 {
			runtime.Gosched()
		}
		runtime.GC()
		for j := range notes {
			i := count - 1 - j
			select {
			case got := <-woken:
				t.Fatalf("round %d: sleeper %d woke up without Wakeup", round, got)
			default:
			}
			notes[i].Wakeup()
			if got := <-woken; got != i {
				t.Fatalf("round %d: sleeper %d woke up, want %d", round, got, i)
			}
			runtime.GC()
		}
	}
}
