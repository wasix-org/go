// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package wasi_test

import (
	"bufio"
	"internal/testenv"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// buildWasip1 builds testdata/name.go for wasip1 and returns the module's path.
func buildWasip1(t *testing.T, name string) string {
	testenv.MustHaveGoBuild(t)
	bin := filepath.Join(t.TempDir(), name+".wasm")
	cmd := exec.Command(testenv.GoToolPath(t), "build", "-o", bin, "./testdata/"+name+".go")
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return bin
}

// startWasip1 runs a module until it prints "waiting" to stderr, and returns
// the command and the rest of its stderr. If the module prints something else,
// startWasip1 returns that text as the error output instead of a command.
func startWasip1(t *testing.T, args ...string) (cmd *exec.Cmd, stderr io.Reader, errOutput string) {
	// Unlike go run, the script replaces itself with the WASI runtime, so that
	// killing the command stops the module.
	script := filepath.Join(testenv.GOROOT(t), "lib", "wasm", "go_wasip1_wasm_exec")
	cmd = exec.Command(script, args...)
	cmd.Env = os.Environ()
	if os.Getenv("GOWASIRUNTIME") == "wasmer" {
		cmd.Env = append(cmd.Env, "GOWASIRUNTIMEARGS=--quiet --net")
	}
	pipe, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var out string
	r := bufio.NewReader(pipe)
	for {
		line, err := r.ReadString('\n')
		if line == "waiting\n" {
			return cmd, r, ""
		}
		out += line
		if err != nil {
			cmd.Wait()
			return nil, nil, out
		}
	}
}

// Waiting for a signal must not keep goroutines that wait for network I/O from
// running.
func TestSignalHTTP(t *testing.T) {
	if target != "wasip1/wasm" {
		t.Skip()
	}
	if os.Getenv("GOWASIRUNTIME") != "wasmer" {
		t.Skip("WASI runtime does not support net.Listen")
	}

	bin := buildWasip1(t, "signalhttp")

	// Another process can take the port before the module listens on it.
	// Try again with another port then.
	var addr, errOutput string
	var cmd *exec.Cmd
	for range 5 {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr = l.Addr().String()
		l.Close()
		if cmd, _, errOutput = startWasip1(t, bin, addr); cmd != nil {
			break
		}
	}
	if cmd == nil {
		t.Fatalf("server did not start:\n%s", errOutput)
	}
	defer cmd.Wait()
	defer cmd.Process.Kill()

	client := &http.Client{Timeout: 10 * time.Second}
	for i := range 3 {
		// Let the server become idle, so that it has to poll for the request.
		// If the data is already there, accept and read return it right away.
		time.Sleep(200 * time.Millisecond)
		resp, err := client.Get("http://" + addr)
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || string(body) != "ok" {
			t.Fatalf("request %d: got body %q, error %v", i, body, err)
		}
	}
}

// A program that only waits for a signal keeps waiting, as on other systems.
// It must not fail with "all goroutines are asleep - deadlock!".
func TestSignalWait(t *testing.T) {
	if target != "wasip1/wasm" {
		t.Skip()
	}

	cmd, stderr, errOutput := startWasip1(t, buildWasip1(t, "signalwait"))
	if cmd == nil {
		t.Fatalf("program did not start:\n%s", errOutput)
	}

	// Stderr only reaches EOF by itself if the program exits.
	kill := time.AfterFunc(time.Second, func() { cmd.Process.Kill() })
	rest, _ := io.ReadAll(stderr)
	exited := kill.Stop()
	cmd.Wait()
	if exited || len(rest) > 0 {
		t.Fatalf("program did not keep waiting (exited: %v):\n%s", exited, rest)
	}
}
