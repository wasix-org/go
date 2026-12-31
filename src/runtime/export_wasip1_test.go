// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

// Note exposes note for testing.
type Note struct{ n note }

func (n *Note) Clear()              { noteclear(&n.n) }
func (n *Note) Wakeup()             { notewakeup(&n.n) }
func (n *Note) Sleep(ns int64) bool { return notetsleepg(&n.n, ns) }
