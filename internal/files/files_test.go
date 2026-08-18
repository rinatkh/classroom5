package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadWriteSmallFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.txt")
	if err := WriteSmallFile(path, "hello"); err != nil {
		t.Fatal(err)
	}
	got, err := ReadSmallFile(path)
	if err != nil || got != "hello" {
		t.Fatalf("got %q err %v", got, err)
	}
	if _, err := ReadSmallFile(filepath.Join(dir, "missing.txt")); err == nil {
		t.Fatal("expected missing file error")
	}
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CopyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "abc" {
		t.Fatalf("got %q err %v", got, err)
	}
	if err := CopyFile(filepath.Join(dir, "missing.txt"), dst); err == nil {
		t.Fatal("expected source error")
	}
}

func TestCountLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lines.txt")
	if err := os.WriteFile(path, []byte("a\nb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := CountLines(path)
	if err != nil || got != 2 {
		t.Fatalf("got %d err %v", got, err)
	}
}

func TestFileStatus(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "exists.txt")
	if err := os.WriteFile(path, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := FileStatus(path); got != "exists" {
		t.Fatalf("got %q", got)
	}
	if got := FileStatus(filepath.Join(dir, "missing.txt")); got != "missing" {
		t.Fatalf("got %q", got)
	}
}

func TestExample(t *testing.T) {
	want := "readfile: \"alpha\\nbeta\\n\"\n" +
		"copy: \"alpha\\nbeta\\n\"\n" +
		"lines: 2\n" +
		"missing: missing"
	if got := Example(); got != want {
		t.Fatalf("unexpected output:\n\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}
