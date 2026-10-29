// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix

package os_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWasixRootOpen(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "nested")
	if err := os.Mkdir(nested, 0o777); err != nil {
		t.Fatal(err)
	}
	want := []byte("root contents")
	if err := os.WriteFile(filepath.Join(nested, "file"), want, 0o666); err != nil {
		t.Fatal(err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("OpenRoot: %v", err)
	}
	defer root.Close()

	got, err := root.ReadFile("nested/file")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("ReadFile = %q, want %q", got, want)
	}
	info, err := root.Stat("nested/file")
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.IsDir() || info.Size() != int64(len(want)) {
		t.Fatalf("Stat = {mode: %v, size: %d}, want regular file of size %d", info.Mode(), info.Size(), len(want))
	}
	if _, err := root.Open("../outside"); err == nil {
		t.Fatal("Open outside root succeeded")
	}
}
