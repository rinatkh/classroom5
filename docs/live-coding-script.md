# Сценарий классной работы 5

## 1. Интерфейсы — 15–18 минут

1. Открыть `internal/interfaces/interfaces.go`.
2. Показать `Notifier` и две структуры, которые не пишут `implements`, но имеют нужный метод.
3. Запустить `make run-01_interfaces`.
4. Спросить: что будет, если у `EmailNotifier.Notify` поменять возвращаемый тип?
5. Показать `Describe(v any)` и объяснить динамический тип interface value.

## 2. Method set `T` и `*T` — 12–15 минут

1. Открыть `internal/methodsets/methodsets.go`.
2. Показать `Label()` на value receiver и `Rename()` на pointer receiver.
3. Объяснить таблицу: `T` имеет только методы `T`, а `*T` имеет методы `T` и `*T`.
4. Запустить `make run-02_methodsets`.
5. Спросить: почему `Account` реализует `Labeler`, но не `Renamer`?

## 3. `io.Reader` / `io.Writer` — 15–18 минут

1. Открыть `internal/ioflow/ioflow.go`.
2. Показать, что `ReadAllText` принимает не файл, а `io.Reader`.
3. Заменить `strings.Reader` на другой reader в объяснении.
4. Показать `bytes.Buffer` как writer для тестов.
5. Запустить `make run-03_io`.

## 4. Аргументы командной строки — 10–12 минут

1. Открыть `cmd/04_args/main.go` и показать, что `os.Args` имеет тип `[]string`.
2. Объяснить: `os.Args[0]` — путь запуска программы, а пользовательские аргументы начинаются с `os.Args[1:]`.
3. Запустить `go run ./cmd/04_args "Maria Petrova" 2` и показать, что кавычки сохраняют имя с пробелом как один аргумент.
4. Открыть `internal/cliargs/cliargs.go`: `main` передаёт аргументы и `os.Stdout`, а `Parse` и `Run` содержат проверяемую логику.
5. Запустить `make test-args`, затем показать integration-тест с теми же аргументами.
6. Спросить: почему нельзя читать `os.Args[1]` до проверки длины слайса?

## 5. Файлы — 15–18 минут

1. Открыть `internal/files/files.go`.
2. Сравнить `os.ReadFile` / `os.WriteFile` и `os.Open` / `os.Create`.
3. Показать `defer Close` сразу после успешного открытия файла.
4. Показать `bufio.Scanner` и обязательный `scanner.Err()`.
5. Показать `errors.Is(err, os.ErrNotExist)`.
6. Запустить `make run-05_files`.

## 6. Общий пример и тесты — 10–12 минут

1. Открыть `internal/common/common.go`.
2. Показать маленький интерфейс `Storage`.
3. Сравнить `MemoryStorage` и `DiskStorage`.
4. Запустить `make run-06_common`.
5. Открыть unit-тесты и integration-тесты.
6. Завершить `make ci`.
