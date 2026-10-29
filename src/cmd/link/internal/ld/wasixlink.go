// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const wasixGoTableBase = 4096

const (
	wasixNamespaceImportModule        = "wasix_32v1"
	wasixNamespaceImportName          = "proc_namespace_v1"
	wasixFDChdirImportName            = "fd_chdir_v1"
	wasixFDChdirBridgeSymbol          = "__go_wasix_fd_chdir_v1"
	wasixNamespaceRootFD              = 1<<31 - 1
	wasixNamespaceConstructorPriority = 51
)

func wasixNamespaceBridgeSource() string {
	return fmt.Sprintf(`#include <limits.h>
#include <stdint.h>
#include <stdlib.h>
#include <wasi/libc.h>

_Static_assert(INT_MAX == %d, "WASIX namespace root descriptor must fit in int");

extern int32_t wasix_proc_namespace_v1(void)
    __attribute__((import_module("%s"), import_name("%s")));
extern int32_t wasix_fd_chdir_v1(int32_t fd)
    __attribute__((import_module("%s"), import_name("%s")));

int32_t %s(int32_t fd) {
	return wasix_fd_chdir_v1(fd);
}

volatile int __wasilibc_populate_preopens_init = 1;

__attribute__((constructor(%d)))
static void wasix_register_namespace_root(void) {
	int32_t fd = wasix_proc_namespace_v1();
	if (fd != INT_MAX || __wasilibc_register_preopened_fd((int)fd, "/") != 0)
		abort();
}
`, wasixNamespaceRootFD, wasixNamespaceImportModule, wasixNamespaceImportName,
		wasixNamespaceImportModule, wasixFDChdirImportName, wasixFDChdirBridgeSymbol,
		wasixNamespaceConstructorPriority)
}

func wasixLinkInputArgs(goObject string, hostObjects []string, namespaceBridge string, linkFlags, externalLinkerFlags []string) []string {
	args := []string{goObject}
	args = append(args, hostObjects...)
	args = append(args, namespaceBridge)
	args = append(args, linkFlags...)
	return append(args, externalLinkerFlags...)
}

func (ctxt *Link) compileWasixNamespaceBridge(extld []string) string {
	source := filepath.Join(*flagTmpdir, "go-wasix-namespace.c")
	object := filepath.Join(*flagTmpdir, "go-wasix-namespace.o")
	if err := os.WriteFile(source, []byte(wasixNamespaceBridgeSource()), 0666); err != nil {
		Exitf("writing WASIX namespace bridge failed: %v", err)
	}
	argv := append(wasixExternalLinker(extld), "-c", "-x", "c", "-Werror=unknown-attributes", "-o", object, source)
	cmd := exec.Command(argv[0], argv[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		Exitf("compiling WASIX namespace bridge failed: %v\n%s\n%s", err, cmd, out)
	}
	if len(bytes.TrimSpace(out)) != 0 {
		ctxt.Logf("%s", out)
		if !strings.HasSuffix(string(out), "\n") {
			ctxt.Logf("\n")
		}
	}
	cleanTimeStamps([]string{object})
	return object
}

func (ctxt *Link) hostlinkWasix() {
	extld := ctxt.extld()
	argv := wasixExternalLinker(extld)
	argv = append(argv,
		"-o", *flagOutfile,
		fmt.Sprintf("-Wl,--table-base=%d", wasixGoTableBase),
		"-Wl,--export-table",
	)
	if *FlagS || debug_s {
		argv = append(argv, "-s")
	} else if *FlagW {
		argv = append(argv, "-Wl,-S")
	}

	hostObjCopyPaths := ctxt.hostobjCopy()
	godotopath := filepath.Join(*flagTmpdir, "go.o")
	cleanTimeStamps(append([]string{godotopath}, hostObjCopyPaths...))
	namespaceBridge := ctxt.compileWasixNamespaceBridge(extld)
	argv = append(argv, wasixLinkInputArgs(godotopath, hostObjCopyPaths, namespaceBridge, ldflag, flagExtldflags)...)
	argv = ctxt.passLongArgsInResponseFile(argv, "")

	if ctxt.Debugvlog != 0 {
		ctxt.Logf("host link:")
		for _, arg := range argv {
			ctxt.Logf(" %q", arg)
		}
		ctxt.Logf("\n")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(), "WASIXCC_RUN_WASM_OPT=no")
	out, err := cmd.CombinedOutput()
	if err != nil {
		Exitf("running %s failed: %v\n%s\n%s", argv[0], err, cmd, out)
	}
	if len(bytes.TrimSpace(out)) != 0 {
		ctxt.Logf("%s", out)
		if !strings.HasSuffix(string(out), "\n") {
			ctxt.Logf("\n")
		}
	}
}

func wasixExternalLinker(extld []string) []string {
	return append([]string(nil), extld...)
}
