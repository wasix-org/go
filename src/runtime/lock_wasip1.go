// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasip1

package runtime

import "unsafe"

// wasm has no support for threads yet. There is no preemption.
// See proposal: https://github.com/WebAssembly/threads
// Waiting for a mutex or timeout is implemented as a busy loop
// while allowing other goroutines to run.

const (
	mutex_unlocked = 0
	mutex_locked   = 1

	active_spin     = 4
	active_spin_cnt = 30
)

type mWaitList struct{}

func lockVerifyMSize() {}

func mutexContended(l *mutex) bool {
	return false
}

func lock(l *mutex) {
	lockWithRank(l, getLockRank(l))
}

func lock2(l *mutex) {
	if l.key == mutex_locked {
		// wasm is single-threaded so we should never
		// observe this.
		throw("self deadlock")
	}
	gp := getg()
	if gp.m.locks < 0 {
		throw("lock count")
	}
	gp.m.locks++
	l.key = mutex_locked
}

func unlock(l *mutex) {
	unlockWithRank(l)
}

func unlock2(l *mutex) {
	if l.key == mutex_unlocked {
		throw("unlock of unlocked lock")
	}
	gp := getg()
	gp.m.locks--
	if gp.m.locks < 0 {
		throw("lock count")
	}
	l.key = mutex_unlocked
}

// One-time notifications.
//
// A note's key is note_cleared, note_woken, or the address of the g that is
// parked in notetsleepg. The g needs no other reference: allgs keeps it alive.

const (
	note_cleared = 0
	note_woken   = 1
)

// noteWaiters is the number of goroutines parked in notetsleepg.
var noteWaiters int

func noteclear(n *note) {
	n.key = note_cleared
}

func notewakeup(n *note) {
	key := n.key
	if key == note_woken {
		print("notewakeup - double wakeup (", key, ")\n")
		throw("notewakeup - double wakeup")
	}
	n.key = note_woken
	if key != note_cleared {
		goready(guintptr(key).ptr(), 1)
	}
}

func notesleep(n *note) {
	throw("notesleep not supported by wasi")
}

func notetsleep(n *note, ns int64) bool {
	throw("notetsleep not supported by wasi")
	return false
}

// same as runtime·notetsleep, but called on user g (not g0)
func notetsleepg(n *note, ns int64) bool {
	gp := getg()
	if gp == gp.m.g0 {
		throw("notetsleepg on g0")
	}

	if ns < 0 {
		// Park instead of yielding in a loop. A goroutine that is always
		// runnable keeps findRunnable from ever reaching netpoll, so
		// goroutines waiting for I/O would never run again.
		if n.key == note_woken {
			return true
		}
		if n.key != note_cleared {
			throw("notetsleepg - waiter out of sync")
		}
		// There is only one thread and no preemption, so notewakeup
		// can't run before gopark has parked the goroutine.
		n.key = uintptr(unsafe.Pointer(gp))
		noteWaiters++
		gopark(nil, nil, waitReasonZero, traceBlockGeneric, 1)
		noteWaiters--
		return true
	}

	deadline := nanotime() + ns
	for {
		if n.key != note_cleared {
			return true
		}
		if sched_yield() != 0 {
			throw("sched_yield failed")
		}
		Gosched()
		if nanotime() >= deadline {
			return false
		}
	}
}

// beforeIdle gets called by the scheduler if no goroutine is awake.
//
// On systems with threads, a goroutine in notetsleepg blocks its thread, so
// checkdead doesn't report a deadlock while, for example, os/signal waits for
// a signal. Keep that behavior: if such goroutines are all that is left, with
// no I/O or timer that netpoll would wait for, sleep here instead of going on
// to checkdead.
func beforeIdle(now, pollUntil int64) (gp *g, otherReady bool) {
	if noteWaiters == 0 || pollUntil != 0 || netpollAnyWaiters() {
		return nil, false
	}
	// The host may be unable to interrupt the sleep, so keep it short.
	// The scheduler calls beforeIdle again.
	usleep(1e6)
	return nil, true
}

func checkTimeouts() {}

//go:wasmimport wasi_snapshot_preview1 sched_yield
func sched_yield() errno
