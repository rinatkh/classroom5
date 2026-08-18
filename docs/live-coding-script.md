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

## 4. Файлы — 15–18 минут

1. Открыть `internal/files/files.go`.
2. Сравнить `os.ReadFile` / `os.WriteFile` и `os.Open` / `os.Create`.
3. Показать `defer Close` сразу после успешного открытия файла.
4. Показать `bufio.Scanner` и обязательный `scanner.Err()`.
5. Показать `errors.Is(err, os.ErrNotExist)`.
6. Запустить `make run-04_files`.

## 5. Общий пример и тесты — 10–12 минут

1. Открыть `internal/common/common.go`.
2. Показать маленький интерфейс `Storage`.
3. Сравнить `MemoryStorage` и `DiskStorage`.
4. Запустить `make run-05_common`.
5. Открыть unit-тесты и integration-тесты.
6. Завершить `make ci`.
