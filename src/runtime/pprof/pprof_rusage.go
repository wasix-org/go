// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix

package pprof

import (
	"fmt"
	"io"
	"runtime"
	"syscall"
)

// Adds MaxRSS to platforms that are supported.
func addMaxRSS(w io.Writer) {
	var rusage syscall.Rusage
	err := syscall.Getrusage(syscall.RUSAGE_SELF, &rusage)
	if err != nil || rusage.Maxrss == 0 {
		return
	}
	fmt.Fprintf(w, "# MaxRSS = %d\n", uintptr(rusage.Maxrss)*maxRSSUnit(runtime.GOOS))
}

func maxRSSUnit(goos string) uintptr {
	switch goos {
	case "aix", "android", "dragonfly", "freebsd", "linux", "netbsd", "openbsd":
		return 1024
	case "darwin", "ios":
		return 1
	case "illumos", "solaris":
		return uintptr(syscall.Getpagesize())
	case "wasix":
		// WASIX does not expose process RSS usage.
		return 1
	default:
		panic("unsupported OS")
	}
}
