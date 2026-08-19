package files

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func ReadSmallFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func WriteSmallFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func CopyFile(srcPath, dstPath string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer func(src *os.File) {
		errClose := src.Close()
		if errClose != nil {
			err = errClose
		}
	}(src)

	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer func(dst *os.File) {
		errClose := dst.Close()
		if errClose != nil {
			err = errClose
		}
	}(dst)

	_, err = io.Copy(dst, src)
	return err
}

func CountLines(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		count++
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return count, nil
}

func FileStatus(path string) string {
	file, err := os.Open(path)
	if err == nil {
		_ = file.Close()
		return "exists"
	}
	if errors.Is(err, os.ErrNotExist) {
		return "missing"
	}
	if errors.Is(err, os.ErrPermission) {
		return "permission"
	}
	return "other-error"
}

func Example() string {
	var out strings.Builder

	dir, err := os.MkdirTemp("", "classroom5-files-*")
	if err != nil {
		return "temp error: " + err.Error()
	}
	defer os.RemoveAll(dir)

	input := filepath.Join(dir, "input.txt")
	copyPath := filepath.Join(dir, "copy.txt")

	// Тема: os.WriteFile/os.ReadFile удобны для маленьких файлов, которые можно целиком держать в памяти.
	_ = WriteSmallFile(input, "alpha\nbeta\n")
	text, _ := ReadSmallFile(input)
	fmt.Fprintf(&out, "readfile: %q\n", text)

	// Тема: os.Open/os.Create возвращают *os.File. Файл нужно закрывать через defer Close.
	_ = CopyFile(input, copyPath)
	copied, _ := ReadSmallFile(copyPath)
	fmt.Fprintf(&out, "copy: %q\n", copied)

	// Тема: bufio.Scanner подходит для построчной обработки файла без чтения всего файла сразу.
	count, _ := CountLines(input)
	fmt.Fprintf(&out, "lines: %d\n", count)

	// Тема: errors.Is проверяет типовую файловую ошибку, даже если она обёрнута внутри PathError.
	fmt.Fprintf(&out, "missing: %s", FileStatus(filepath.Join(dir, "missing.txt")))

	return out.String()
}
