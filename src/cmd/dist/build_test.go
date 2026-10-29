// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"go/build"
	"internal/platform"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestMustLinkExternal verifies that the mustLinkExternal helper
// function matches internal/platform.MustLinkExternal.
func TestMustLinkExternal(t *testing.T) {
	for _, goos := range okgoos {
		for _, goarch := range okgoarch {
			for _, cgoEnabled := range []bool{true, false} {
				got := mustLinkExternal(goos, goarch, cgoEnabled)
				want := platform.MustLinkExternal(goos, goarch, cgoEnabled)
				if got != want {
					t.Errorf("mustLinkExternal(%q, %q, %v) = %v; want %v", goos, goarch, cgoEnabled, got, want)
				}
			}
		}
	}
}

func TestWasixDefaultCC(t *testing.T) {
	generated := defaultCCFunc("DefaultCC", map[string]string{"": "gcc"})
	if !strings.Contains(generated, "goos == `wasix` && goarch == `wasm32`") ||
		!strings.Contains(generated, "return `wasixcc`") {
		t.Fatalf("generated default compiler does not select wasixcc:\n%s", generated)
	}
}

func TestWasixWasm32LinkerSources(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	srcDir := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
	ctxt := build.Default
	ctxt.GOOS = "wasix"
	ctxt.GOARCH = "wasm32"
	for name, want := range map[string]bool{
		"cmd/link/internal/ld/execarchive.go":        false,
		"cmd/link/internal/ld/execarchive_noexec.go": true,
	} {
		dir, file := filepath.Split(filepath.Join(srcDir, filepath.FromSlash(name)))
		got, err := ctxt.MatchFile(dir, file)
		if err != nil {
			t.Errorf("MatchFile(%q): %v", name, err)
			continue
		}
		if got != want {
			t.Errorf("MatchFile(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestRequiredBootstrapVersion(t *testing.T) {
	testCases := map[string]string{
		"1.22": "1.20",
		"1.23": "1.20",
		"1.24": "1.22",
		"1.25": "1.22",
		"1.26": "1.24",
		"1.27": "1.24",
	}

	for v, want := range testCases {
		if got := requiredBootstrapVersion(v); got != want {
			t.Errorf("requiredBootstrapVersion(%v): got %v, want %v", v, got, want)
		}
	}
}

func TestWasixWasm32TargetTags(t *testing.T) {
	oldGOOS, oldGOARCH := goos, goarch
	defer func() {
		goos, goarch = oldGOOS, oldGOARCH
	}()
	goos, goarch = "wasix", "wasm32"

	for tag, want := range map[string]bool{
		"wasix":  true,
		"wasm32": true,
		"unix":   true,
		"linux":  false,
		"wasip1": false,
		"wasm":   false,
	} {
		if got := matchtag(tag); got != want {
			t.Errorf("matchtag(%q) = %v, want %v", tag, got, want)
		}
	}
	if enabled, ok := cgoEnabled["wasix/wasm32"]; !ok || !enabled {
		t.Errorf("cgoEnabled[wasix/wasm32] = %v, %v; want true, true", enabled, ok)
	}
}

func TestWebAssemblyArchitectureSources(t *testing.T) {
	srcDir := filepath.Join(runtime.GOROOT(), "src")
	ctxt := build.Default
	ctxt.GOOS = "wasix"
	ctxt.GOARCH = "wasm32"

	match := func(sources map[string]bool) {
		for name, want := range sources {
			dir, file := filepath.Split(filepath.Join(srcDir, filepath.FromSlash(name)))
			got, err := ctxt.MatchFile(dir, file)
			if err != nil {
				t.Errorf("MatchFile(%q): %v", name, err)
				continue
			}
			if got != want {
				t.Errorf("MatchFile(%q) = %v, want %v", name, got, want)
			}
		}
	}

	match(map[string]bool{
		"crypto/internal/fips140/bigmod/nat_noasm.go":         true,
		"crypto/internal/fips140/bigmod/nat_wasm.go":          false,
		"crypto/internal/fips140/drbg/entropy_fips140.go":     false,
		"crypto/internal/fips140/drbg/entropy_webassembly.go": true,
		"encoding/binary/native_endian_little.go":             true,
		"internal/goarch/goarch_wasm32.go":                    true,
		"math/big/arith_webassembly.s":                        true,
		"math/floor_asm.go":                                   true,
		"math/floor_noasm.go":                                 false,
		"math/floor_webassembly.s":                            true,
		"os/executable_path.go":                               true,
		"os/executable_webassembly.go":                        false,
		"os/pipe2_unix.go":                                    true,
		"os/pipe_wasm.go":                                     false,
		"reflect/asm_wasm.s":                                  false,
		"reflect/asm_wasm32.s":                                true,
		"vendor/golang.org/x/sys/cpu/cpu_webassembly.go":      true,
		"vendor/golang.org/x/sys/cpu/endian_little.go":        true,
	})

	ctxt.GOOS = "js"
	ctxt.GOARCH = "wasm"
	match(map[string]bool{
		"crypto/internal/fips140/bigmod/nat_noasm.go":         false,
		"crypto/internal/fips140/bigmod/nat_wasm.go":          true,
		"crypto/internal/fips140/drbg/entropy_webassembly.go": true,
		"internal/goarch/goarch_wasm32.go":                    false,
		"math/big/arith_webassembly.s":                        true,
		"math/floor_webassembly.s":                            true,
		"os/executable_webassembly.go":                        true,
		"os/pipe2_unix.go":                                    false,
		"os/pipe_wasm.go":                                     true,
		"reflect/asm_wasm.s":                                  true,
		"reflect/asm_wasm32.s":                                false,
		"vendor/golang.org/x/sys/cpu/cpu_webassembly.go":      true,
	})

	ctxt.GOOS = "linux"
	ctxt.GOARCH = "amd64"
	match(map[string]bool{
		"crypto/internal/fips140/drbg/entropy_webassembly.go": false,
		"internal/goarch/goarch_wasm32.go":                    false,
		"math/big/arith_webassembly.s":                        false,
		"math/floor_webassembly.s":                            false,
		"vendor/golang.org/x/sys/cpu/cpu_webassembly.go":      false,
	})

	ctxt.GOOS = "wasix"
	ctxt.GOARCH = "wasm32"
	ctxt.BuildTags = []string{"goexperiment.simd"}
	match(map[string]bool{
		"simd/archsimd/ops_webassembly.go":          true,
		"simd/archsimd/slicepart_webassembly.go":    true,
		"simd/archsimd/types_webassembly.go":        true,
		"simd/internal/bridge/decls_webassembly.go": true,
		"simd/midway_webassembly.go":                true,
		"simd/simd_emulated.go":                     false,
		"simd/tofrom_webassembly.go":                true,
	})
}
