package common

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemoryStorage(t *testing.T) {
	s := NewMemoryStorage()
	if err := s.Write("a.txt", "value"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Read("a.txt")
	if err != nil || got != "value" {
		t.Fatalf("got %q err %v", got, err)
	}
	if _, err := s.Read("missing.txt"); err == nil {
		t.Fatal("expected missing error")
	}
}

func TestDiskStorage(t *testing.T) {
	dir := t.TempDir()
	s := DiskStorage{Dir: dir}
	if err := s.Write("a.txt", "value"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Read("a.txt")
	if err != nil || got != "value" {
		t.Fatalf("got %q err %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
}

func TestBuildReport(t *testing.T) {
	s := NewMemoryStorage()
	_ = s.Write("input.txt", "a\nb")
	if got := BuildReport(s, "input.txt", "report.txt"); got != "ok" {
		t.Fatalf("got %q", got)
	}
	if got := s.Files["report.txt"]; got != "lines=2" {
		t.Fatalf("got %q", got)
	}
	if got := BuildReport(s, "missing.txt", "missing_report.txt"); got != "missing" {
		t.Fatalf("got %q", got)
	}
	if got := s.Files["missing_report.txt"]; got != "missing input" {
		t.Fatalf("got %q", got)
	}
}

func TestExample(t *testing.T) {
	want := "memory: status=ok report=lines=3\n" +
		"disk: status=ok report=lines=2\n" +
		"missing: status=missing report=missing input"
	if got := Example(); got != want {
		t.Fatalf("unexpected output:\n\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}
