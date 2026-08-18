package ioflow

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

type brokenReader struct{}

func (brokenReader) Read(_ []byte) (int, error) { return 0, errors.New("read failed") }

type brokenWriter struct{}

func (brokenWriter) Write(_ []byte) (int, error) { return 0, errors.New("write failed") }

func TestReadAllText(t *testing.T) {
	got, err := ReadAllText(strings.NewReader("abc"))
	if err != nil || got != "abc" {
		t.Fatalf("got %q err %v", got, err)
	}
	if _, err := ReadAllText(brokenReader{}); err == nil {
		t.Fatal("expected read error")
	}
}

func TestWriteLines(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteLines(&buf, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != "a\nb\n" {
		t.Fatalf("got %q", got)
	}
	if err := WriteLines(brokenWriter{}, []string{"a"}); err == nil {
		t.Fatal("expected write error")
	}
}

func TestUppercaseCopy(t *testing.T) {
	var buf bytes.Buffer
	n, err := UppercaseCopy(&buf, strings.NewReader("go"))
	if err != nil || n != 2 || buf.String() != "GO" {
		t.Fatalf("n=%d value=%q err=%v", n, buf.String(), err)
	}
	if _, err := UppercaseCopy(io.Discard, brokenReader{}); err == nil {
		t.Fatal("expected read error")
	}
}

func TestScanNonEmptyLines(t *testing.T) {
	got, err := ScanNonEmptyLines(strings.NewReader("a\n\n b \n"))
	want := []string{"a", "b"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v err %v", got, err)
	}
	if _, err := ScanNonEmptyLines(brokenReader{}); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestExample(t *testing.T) {
	want := "read: go interfaces\n" +
		"write: \"one\\ntwo\\n\"\n" +
		"copy: n=8 value=SMALL IO\n" +
		"scan: alpha,beta"
	if got := Example(); got != want {
		t.Fatalf("unexpected output:\n\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}
