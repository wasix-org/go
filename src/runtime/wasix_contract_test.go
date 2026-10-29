// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !wasix

package runtime_test

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestWasixRuntimeSourceSet(t *testing.T) {
	context := wasixBuildContext()
	pkg, err := context.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}

	selected := make(map[string]bool)
	for _, name := range append(pkg.GoFiles, pkg.SFiles...) {
		selected[name] = true
	}
	for _, name := range []string{"asm_wasm32.s", "lock_sema.go", "mem_wasix_wasm32.go", "netpoll_wasix.go", "os_wasix_wasm32.go", "sys_wasix_wasm32.go"} {
		if !selected[name] {
			t.Errorf("WASIX runtime source set does not include %s", name)
		}
	}
	for _, name := range []string{"mmap.go", "os_wasm.go", "signal_unix.go", "stubs2.go"} {
		if selected[name] {
			t.Errorf("WASIX runtime source set unexpectedly includes %s", name)
		}
	}

	functions := make(map[string]string)
	for _, name := range pkg.GoFiles {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name == "init" {
				continue
			}
			if previous := functions[fn.Name.Name]; previous != "" {
				t.Errorf("WASIX runtime selects duplicate function %s in %s and %s", fn.Name.Name, previous, name)
			}
			functions[fn.Name.Name] = name
		}
	}

	cgo, err := context.ImportDir("cgo", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(cgo.SFiles, "asm_wasm32.s") {
		t.Error("WASIX runtime/cgo source set does not include asm_wasm32.s")
	}
}

func TestWasixRuntimeDependencySourceSets(t *testing.T) {
	context := wasixBuildContext()
	tests := []struct {
		dir      string
		selected []string
		excluded []string
	}{
		{
			"../internal/runtime/atomic",
			[]string{"atomic_andor_wasm32.go", "atomic_wasm32.go", "atomic_wasm32.s", "types_64bit.go"},
			[]string{"atomic_andor_generic.go", "atomic_wasm.go", "atomic_wasm.s", "stubs.go"},
		},
		{"../internal/runtime/maps", []string{"runtime_hash32.go"}, nil},
		{"../internal/cpu", []string{"cpu_wasm32.go"}, []string{"cpu_wasm.go"}},
		{
			"../internal/bytealg",
			[]string{"compare_generic.go", "equal_wasm32.s", "indexbyte_generic.go"},
			[]string{"compare_wasm.s", "equal_wasm.s", "indexbyte_wasm.s"},
		},
	}
	for _, test := range tests {
		pkg, err := context.ImportDir(test.dir, 0)
		if err != nil {
			t.Errorf("%s: %v", test.dir, err)
			continue
		}
		selected := make(map[string]bool)
		for _, name := range append(pkg.GoFiles, pkg.SFiles...) {
			selected[name] = true
		}
		for _, name := range test.selected {
			if !selected[name] {
				t.Errorf("%s: WASIX source set does not include %s", test.dir, name)
			}
		}
		for _, name := range test.excluded {
			if selected[name] {
				t.Errorf("%s: WASIX source set unexpectedly includes %s", test.dir, name)
			}
		}
	}
}

func TestWasixSyscallSourceSet(t *testing.T) {
	context := wasixBuildContext()
	pkg, err := context.ImportDir("../syscall", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(pkg.GoFiles, "syscall_wasix.go") {
		t.Error("WASIX syscall source set does not include syscall_wasix.go")
	}
}

func TestWasixCgoNetResolverSourceSet(t *testing.T) {
	context := wasixBuildContext()
	context.CgoEnabled = true
	pkg, err := context.ImportDir("../net", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(pkg.GoFiles, "cgo_stub.go") {
		t.Error("WASIX cgo net source set does not include cgo_stub.go")
	}
	if len(pkg.CgoFiles) != 0 {
		t.Errorf("WASIX cgo net source set includes resolver files: %v", pkg.CgoFiles)
	}
}

func wasixBuildContext() build.Context {
	context := build.Default
	context.GOOS = "wasix"
	context.GOARCH = "wasm32"
	context.CgoEnabled = false
	context.BuildTags = append(context.BuildTags, "unix")
	return context
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestWasixLibcImportsCarryStackState(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "sys_wasix_wasm32.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	imports := 0
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Doc == nil || !hasWasixLibcImport(fn.Doc) {
			continue
		}
		imports++
		if fn.Type.Params == nil || len(fn.Type.Params.List) == 0 {
			t.Errorf("%s: libc import has no csp parameter", fn.Name)
			continue
		}
		first := fn.Type.Params.List[0]
		star, ok := first.Type.(*ast.StarExpr)
		if !ok {
			t.Errorf("%s: first parameter is not csp *uintptr", fn.Name)
			continue
		}
		name, nameOK := star.X.(*ast.Ident)
		if !nameOK || name.Name != "uintptr" || len(first.Names) != 1 || first.Names[0].Name != "csp" {
			t.Errorf("%s: first parameter is not csp *uintptr", fn.Name)
		}
	}
	if imports == 0 {
		t.Fatal("no //go:wasmimport libc declarations found")
	}
}

func hasWasixLibcImport(group *ast.CommentGroup) bool {
	for _, comment := range group.List {
		if strings.HasPrefix(comment.Text, "//go:wasmimport libc ") {
			return true
		}
	}
	return false
}

func TestWasixHeapHasSingleMemoryOwner(t *testing.T) {
	source, err := os.ReadFile("mem_wasix_wasm32.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"growMemory", "currentMemory", "memory.grow"} {
		if strings.Contains(string(source), forbidden) {
			t.Errorf("WASIX heap bypasses libc with %q", forbidden)
		}
	}
	if !strings.Contains(string(source), "libcMmap") {
		t.Error("WASIX heap does not reserve memory through libc mmap")
	}
	if strings.Contains(string(source), "mmap(v, n, _PROT_NONE, _MAP_ANON|_MAP_PRIVATE, -1, 0)") {
		t.Error("WASIX heap reserves pages with unsupported PROT_NONE")
	}
}

func TestWasixLibcVarargsAreLoweredExplicitly(t *testing.T) {
	source, err := os.ReadFile("sys_wasix_wasm32.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	if !strings.Contains(text, "//go:wasmimport libc __wasilibc_open_nomode") {
		t.Error("WASIX open does not use the non-variadic libc entry point")
	}
	if strings.Contains(text, "//go:wasmimport libc open\n") {
		t.Error("WASIX imports variadic open directly")
	}
	if !strings.Contains(text, "func libcFcntl(csp *uintptr, fd, cmd int32, arg unsafe.Pointer)") {
		t.Error("WASIX fcntl does not pass a wasm32 va_list pointer")
	}
}

func TestWasixPipe2AppliesFlags(t *testing.T) {
	source, err := os.ReadFile("sys_wasix_wasm32.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	if strings.Contains(text, "//go:wasmimport libc pipe2") {
		t.Error("WASIX imports libc pipe2, whose pinned implementation ignores flags")
	}
	for _, want := range []string{"func syscall_pipe2", "libcPipe", "_F_SETFD", "_F_SETFL"} {
		if !strings.Contains(text, want) {
			t.Errorf("WASIX Pipe2 implementation does not use %s", want)
		}
	}
}

func TestWasixPthreadStartUsesFunctionTableSlot(t *testing.T) {
	osSource, err := os.ReadFile("os_wasix_wasm32.go")
	if err != nil {
		t.Fatal(err)
	}
	osText := string(osSource)
	if !strings.Contains(osText, "wasmPCToTableSlot(abi.FuncPCABI0(wasmMStartABI))") {
		t.Error("WASIX pthread start does not map the exported wrapper PC to a function table slot")
	}

	sysSource, err := os.ReadFile("sys_wasm32.go")
	if err != nil {
		t.Fatal(err)
	}
	sysText := string(sysSource)
	for _, want := range []string{"wasmResumeTableLen", "abi.WasmResumeEntrySize", "abi.WasmResumeTableOffset"} {
		if !strings.Contains(sysText, want) {
			t.Errorf("WASIX pthread table lookup does not use %s", want)
		}
	}
	if strings.Contains(osText, "ResumePCBlockBits") {
		t.Error("WASIX pthread start assumes the legacy packed continuation PC")
	}
}

func TestWasixExportsOSSigpipe(t *testing.T) {
	source, err := os.ReadFile("os_wasix_wasm32.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "//go:linkname os_sigpipe os.sigpipe\nfunc os_sigpipe()") {
		t.Error("WASIX runtime does not provide os.sigpipe")
	}
}

func TestWasixDenseResumeDispatch(t *testing.T) {
	source, err := os.ReadFile("asm_wasm.s")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	start := strings.Index(text, "TEXT wasm_pc_f_loop(SB)")
	if start < 0 {
		t.Fatal("cannot find WebAssembly continuation dispatch loop")
	}
	end := strings.Index(text[start:], "TEXT wasm_export_lib(SB)")
	if end < 0 {
		t.Fatal("cannot find WebAssembly continuation dispatch loops")
	}
	loops := text[start : start+end]
	if got := strings.Count(loops, "WASM32_RESUME_FIELD("); got != 4 {
		t.Errorf("checked resume lookups = %d, want 4", got)
	}
	for _, want := range []string{"const_wasmResumeBlockOffset", "const_wasmResumeTableOffset"} {
		if !strings.Contains(loops, want) {
			t.Errorf("dense resume dispatch does not use %s", want)
		}
	}
}

func TestWasixDenseResumeDispatchRejectsInvalidPCs(t *testing.T) {
	source, err := os.ReadFile("asm_wasm.s")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	start := strings.Index(text, "#define WASM32_RESUME_FIELD(OFFSET)")
	if start < 0 {
		t.Fatal("cannot find checked wasm32 resume lookup")
	}
	end := strings.Index(text[start:], "#endif")
	if end < 0 {
		t.Fatal("cannot find checked wasm32 resume lookup")
	}
	lookup := text[start : start+end]
	for _, want := range []string{
		"WASM32_RESUME_PC; \\",
		"I32Eqz; \\",
		"I32Const $runtime·wasmResumeTableLen(SB); \\",
		"I32GeU; \\",
		"I32Const $const_wasmResumeEntrySize; \\",
	} {
		if !strings.Contains(lookup, want) {
			t.Errorf("checked resume lookup does not contain %q", want)
		}
	}
	if got := strings.Count(lookup, "WASM32_RESUME_PC; \\"); got != 3 {
		t.Errorf("synthetic PC loads = %d, want 3 for zero check, bounds check, and lookup", got)
	}
	if got := strings.Count(lookup, "UNDEF; \\"); got != 2 {
		t.Errorf("invalid-PC traps = %d, want 2 for zero and out-of-range PCs", got)
	}
}

func TestWasixAtomicsUseWasmThreadsInstructions(t *testing.T) {
	source, err := os.ReadFile("../internal/runtime/atomic/atomic_wasm32.s")
	if err != nil {
		t.Fatal(err)
	}
	for _, instruction := range []string{
		"I32AtomicLoad", "I64AtomicLoad", "I32AtomicStore", "I64AtomicStore",
		"I32AtomicRmwAdd", "I64AtomicRmwAdd", "I32AtomicRmwCmpxchg", "I64AtomicRmwCmpxchg",
	} {
		if !strings.Contains(string(source), instruction) {
			t.Errorf("WASIX atomic implementation does not use %s", instruction)
		}
	}

	barrier, err := os.ReadFile("asm_wasm.s")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(barrier), "AtomicFence") {
		t.Error("WASIX publication barrier has no WebAssembly atomic fence")
	}
}
