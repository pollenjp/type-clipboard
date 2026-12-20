package usagesvg

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCommittedSVGsMatchByteForByte(t *testing.T) {
	t.Parallel()

	docsImagesDir := filepath.Join("..", "..", "docs", "images")
	files := BuildAll()
	if len(files) != 7 {
		t.Fatalf("BuildAll() returned %d files, want 7", len(files))
	}

	for _, f := range files {
		t.Run(f.Filename, func(t *testing.T) {
			t.Parallel()
			wantPath := filepath.Join(docsImagesDir, f.Filename)
			committed, err := os.ReadFile(wantPath)
			if err != nil {
				t.Fatalf("read %s: %v", wantPath, err)
			}
			if !bytes.Equal(f.Content, committed) {
				t.Fatalf("%s differs from committed SVG (generated %d bytes, committed %d bytes)", f.Filename, len(f.Content), len(committed))
			}
		})
	}
}

func TestGenerateAndCheck(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	// Check on empty directory must fail with ErrOutOfDate.
	if _, err := Generate(dir, true); !errors.Is(err, ErrOutOfDate) {
		t.Fatalf("Generate(empty, check=true) err = %v, want ErrOutOfDate", err)
	}

	// Write all files.
	results, err := Generate(dir, false)
	if err != nil {
		t.Fatalf("Generate(write) err = %v", err)
	}
	if len(results) != 7 {
		t.Fatalf("Generate(write) returned %d results, want 7", len(results))
	}

	// Check must succeed right after writing.
	checkResults, err := Generate(dir, true)
	if err != nil {
		t.Fatalf("Generate(check) err = %v", err)
	}
	if len(checkResults) != 7 {
		t.Fatalf("Generate(check) returned %d results, want 7", len(checkResults))
	}

	// Mutating one file must make check fail with ErrOutOfDate.
	target := filepath.Join(dir, "usage-1-launch.svg")
	if err := os.WriteFile(target, []byte("stale"), 0o644); err != nil {
		t.Fatalf("write stale file: %v", err)
	}
	if _, err := Generate(dir, true); !errors.Is(err, ErrOutOfDate) {
		t.Fatalf("Generate(stale, check=true) err = %v, want ErrOutOfDate", err)
	}
}

func TestHelpers(t *testing.T) {
	t.Parallel()

	if got := num(12.3400); got != "12.34" {
		t.Errorf("num(12.3400) = %q, want %q", got, "12.34")
	}
	if got := num(5.0); got != "5" {
		t.Errorf("num(5.0) = %q, want %q", got, "5")
	}
	if got := pyFloat(14.0); got != "14.0" {
		t.Errorf("pyFloat(14.0) = %q, want %q", got, "14.0")
	}
	if got := pyFloat(14.5); got != "14.5" {
		t.Errorf("pyFloat(14.5) = %q, want %q", got, "14.5")
	}
	if got := esc(`a & <b > "c"`); got != `a &amp; &lt;b &gt; "c"` {
		t.Errorf("esc() = %q", got)
	}
	if got := windowAt(float64(appX+10), float64(appY+10)); got != "" {
		t.Errorf("windowAt(inside app) = %q, want empty", got)
	}
	if got := windowAt(spotVM.x, spotVM.y); got != "vm" {
		t.Errorf("windowAt(spotVM) = %q, want %q", got, "vm")
	}
	if got := rowAt(690, float64(listY+headerH+5)); got != "vm" {
		t.Errorf("rowAt(row 0) = %q, want %q", got, "vm")
	}
	if got := rowAt(10, 10); got != "" {
		t.Errorf("rowAt(outside) = %q, want empty", got)
	}
}
