// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package signal

import (
	"os"
	"syscall"
	"testing"
)

// Stop and Reset wait until the goroutine that receives signals is idle.
func TestStopReset(t *testing.T) {
	for range 3 {
		c := make(chan os.Signal, 1)
		Notify(c, syscall.SIGTERM, syscall.SIGINT)
		Stop(c)
		Notify(c, syscall.SIGTERM)
		Reset(syscall.SIGTERM)
		Notify(c)
		Reset()
		Stop(c)
	}
}
