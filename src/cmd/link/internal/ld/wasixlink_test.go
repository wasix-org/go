// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"cmd/internal/sys"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestWasmFunctionIndexPCMode(t *testing.T) {
	if target := (Target{Arch: sys.ArchWasm}); !target.usesWasmFunctionIndexPC() {
		t.Fatal("the stock wasm target must retain function-index PCs")
	}
	arch32 := *sys.ArchWasm
	arch32.PtrSize = 4
	if target := (Target{Arch: &arch32}); target.usesWasmFunctionIndexPC() {
		t.Fatal("the wasm32 target must retain dense synthetic PCs")
	}
}

func TestWasixExternalLinker(t *testing.T) {
	for _, test := range []struct {
		in, want []string
	}{
		{[]string{"wasixcc"}, []string{"wasixcc"}},
		{[]string{"wasixcc", "-v"}, []string{"wasixcc", "-v"}},
		{[]string{"clang", "--target=wasm32-wasi"}, []string{"clang", "--target=wasm32-wasi"}},
	} {
		if got := wasixExternalLinker(test.in); !slices.Equal(got, test.want) {
			t.Errorf("wasixExternalLinker(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestWasixExternalLinkDoesNotNeedRuntimeCgo(t *testing.T) {
	if externalLinkingNeedsRuntimeCgo("wasix", "wasm32") {
		t.Fatal("wasix/wasm32 external linking must use the runtime libc boundary")
	}
	if !externalLinkingNeedsRuntimeCgo("linux", "amd64") {
		t.Fatal("linux/amd64 external linking must retain runtime/cgo")
	}
}

func TestWasixNamespaceBridgeContract(t *testing.T) {
	source := wasixNamespaceBridgeSource()
	wants := []string{
		fmt.Sprintf(`_Static_assert(INT_MAX == %d,`, wasixNamespaceRootFD),
		fmt.Sprintf("extern int32_t wasix_proc_namespace_v1(void)\n    __attribute__((import_module(\"%s\"), import_name(\"%s\")));", wasixNamespaceImportModule, wasixNamespaceImportName),
		fmt.Sprintf("extern int32_t wasix_fd_chdir_v1(int32_t fd)\n    __attribute__((import_module(\"%s\"), import_name(\"%s\")));", wasixNamespaceImportModule, wasixFDChdirImportName),
		fmt.Sprintf(`int32_t %s(int32_t fd)`, wasixFDChdirBridgeSymbol),
		`return wasix_fd_chdir_v1(fd);`,
		`volatile int __wasilibc_populate_preopens_init = 1;`,
		fmt.Sprintf(`__attribute__((constructor(%d)))`, wasixNamespaceConstructorPriority),
		`int32_t fd = wasix_proc_namespace_v1();`,
		`if (fd != INT_MAX || __wasilibc_register_preopened_fd((int)fd, "/") != 0)`,
		`abort();`,
	}
	for _, want := range wants {
		if !strings.Contains(source, want) {
			t.Errorf("namespace bridge does not contain %q", want)
		}
	}
}

func TestWasixNamespaceBridgePrecedesLibraries(t *testing.T) {
	got := wasixLinkInputArgs("go.o", []string{"cgo.o"}, "namespace.o", []string{"-lgo"}, []string{"-lc"})
	want := []string{"go.o", "cgo.o", "namespace.o", "-lgo", "-lc"}
	if !slices.Equal(got, want) {
		t.Fatalf("WASIX link inputs = %q, want %q", got, want)
	}
}
