package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunGenerateAndCheck(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	var stdout, stderr bytes.Buffer

	if code := run([]string{"-out", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("run(-out) = %d, stderr=%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
	if !strings.Contains(stdout.String(), "usage-7-stop.svg:") {
		t.Fatalf("stdout missing expected filename: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-out", dir, "-check"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run(-check) = %d, stderr=%s", code, stderr.String())
	}

	// Corrupt one SVG and verify -check fails with exit code 1.
	if err := os.WriteFile(filepath.Join(dir, "usage-2-list.svg"), []byte("modified"), 0o644); err != nil {
		t.Fatalf("corrupt svg: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-out", dir, "-check"}, &stdout, &stderr); code != 1 {
		t.Fatalf("run(-check on modified) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "usage-2-list.svg") {
		t.Fatalf("stderr should mention mismatched file, got: %s", stderr.String())
	}
}

func TestRunUsageErrors(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	if code := run([]string{"extra-arg"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run(positional arg) = %d, want 2", code)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-unknown-flag"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run(-unknown-flag) = %d, want 2", code)
	}
}
