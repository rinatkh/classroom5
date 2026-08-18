package ioflow

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
)

func ReadAllText(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func WriteLines(w io.Writer, lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}

func UppercaseCopy(dst io.Writer, src io.Reader) (int64, error) {
	data, err := io.ReadAll(src)
	if err != nil {
		return 0, err
	}
	return io.Copy(dst, strings.NewReader(strings.ToUpper(string(data))))
}

func ScanNonEmptyLines(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	result := make([]string, 0)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		result = append(result, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func Example() string {
	var out strings.Builder

	// Тема: strings.Reader реализует io.Reader. Функции не важно, файл это, строка или сеть.
	text, _ := ReadAllText(strings.NewReader("go interfaces"))
	fmt.Fprintf(&out, "read: %s\n", text)

	// Тема: bytes.Buffer реализует io.Writer. Его удобно использовать в unit-тестах.
	var report bytes.Buffer
	_ = WriteLines(&report, []string{"one", "two"})
	fmt.Fprintf(&out, "write: %q\n", report.String())

	// Тема: io.Reader и io.Writer соединяются через общий поток байт.
	var upper bytes.Buffer
	n, _ := UppercaseCopy(&upper, strings.NewReader("small io"))
	fmt.Fprintf(&out, "copy: n=%d value=%s\n", n, upper.String())

	// Тема: Scanner читает поток построчно и после цикла обязательно проверяется через Err.
	lines, _ := ScanNonEmptyLines(strings.NewReader("alpha\n\n beta \n"))
	fmt.Fprintf(&out, "scan: %s", strings.Join(lines, ","))

	return out.String()
}
