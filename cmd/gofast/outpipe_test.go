// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

//go:build linux || darwin || freebsd

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// -o on a named pipe whose reader goes away ends the command with an
// error. Open for reading too, the pipe would keep it waiting for ever.
func TestOutputPipe(t *testing.T) {
	dir := t.TempDir()
	in, pipe := filepath.Join(dir, "a.txt"), filepath.Join(dir, "pipe")
	// More than a pipe holds.
	if err := os.WriteFile(in, []byte(strings.Repeat("A line of text.\n", 100_000)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skip(err)
	}
	// Opened so that neither this nor the reads wait without end.
	r, err := os.OpenFile(pipe, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-quiet", "-o", pipe, in)
	cmd.Env = append(os.Environ(), "GOFAST_TEST_COMMAND=1")
	var errs strings.Builder
	cmd.Stderr = &errs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for b := make([]byte, 1); ctx.Err() == nil; time.Sleep(time.Millisecond) {
		if n, _ := r.Read(b); n > 0 { // before, it has not opened the pipe
			break
		}
	}
	r.Close()
	cmd.Wait()
	if code := cmd.ProcessState.ExitCode(); ctx.Err() != nil || code != 1 || !strings.Contains(errs.String(), "broken pipe") {
		t.Errorf("status %d, %v, %q", code, ctx.Err(), errs.String())
	}
}
