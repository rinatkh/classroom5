package common

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Storage interface {
	Read(name string) (string, error)
	Write(name string, content string) error
}

type MemoryStorage struct {
	Files map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{Files: make(map[string]string)}
}

func (s *MemoryStorage) Read(name string) (string, error) {
	value, ok := s.Files[name]
	if !ok {
		return "", os.ErrNotExist
	}
	return value, nil
}

func (s *MemoryStorage) Write(name string, content string) error {
	s.Files[name] = content
	return nil
}

type DiskStorage struct {
	Dir string
}

func (s DiskStorage) Read(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(s.Dir, name))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s DiskStorage) Write(name string, content string) error {
	return os.WriteFile(filepath.Join(s.Dir, name), []byte(content), 0o644)
}

func BuildReport(storage Storage, inputName, outputName string) string {
	content, err := storage.Read(inputName)
	if errors.Is(err, os.ErrNotExist) {
		_ = storage.Write(outputName, "missing input")
		return "missing"
	}
	if err != nil {
		_ = storage.Write(outputName, "read error")
		return "error"
	}

	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	report := fmt.Sprintf("lines=%d", len(lines))
	_ = storage.Write(outputName, report)
	return "ok"
}

func Example() string {
	var out strings.Builder

	// Тема: бизнес-функция зависит от маленького интерфейса Storage,
	// поэтому её можно проверить без реальной файловой системы.
	memory := NewMemoryStorage()
	_ = memory.Write("input.txt", "a\nb\nc")
	status := BuildReport(memory, "input.txt", "report.txt")
	report, _ := memory.Read("report.txt")
	fmt.Fprintf(&out, "memory: status=%s report=%s\n", status, report)

	// Тема: та же функция работает с дисковой реализацией, потому что method set совпадает.
	dir, err := os.MkdirTemp("", "classroom5-common-*")
	if err != nil {
		return "temp error: " + err.Error()
	}
	defer os.RemoveAll(dir)

	disk := DiskStorage{Dir: dir}
	_ = disk.Write("input.txt", "one\ntwo")
	status = BuildReport(disk, "input.txt", "report.txt")
	report, _ = disk.Read("report.txt")
	fmt.Fprintf(&out, "disk: status=%s report=%s\n", status, report)

	// Тема: errors.Is позволяет корректно распознать отсутствие файла в обеих реализациях.
	status = BuildReport(disk, "missing.txt", "missing_report.txt")
	report, _ = disk.Read("missing_report.txt")
	fmt.Fprintf(&out, "missing: status=%s report=%s", status, report)

	return out.String()
}
