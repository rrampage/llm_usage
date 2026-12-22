//go:build profile

package main

import (
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestProfilesOnCommandError(t *testing.T) {
	dir := t.TempDir()
	cpu := filepath.Join(dir, "cpu.pprof")
	alloc := filepath.Join(dir, "alloc.pprof")
	t.Setenv("LLM_USAGE_CPUPROFILE", cpu)
	t.Setenv("LLM_USAGE_ALLOCPROFILE", alloc)
	if err := runCLI([]string{"invalid-command"}); err == nil {
		t.Fatal("expected command error")
	}
	for _, path := range []string{cpu, alloc} {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		r, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		if n, err := io.Copy(io.Discard, r); err != nil || n == 0 {
			t.Fatalf("invalid profile %s (%d bytes, error %v)", path, n, err)
		}
	}
	if err := runCLI([]string{"--version"}); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing profile error, got %v", err)
	}
}
