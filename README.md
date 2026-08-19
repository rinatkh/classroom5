# Классная работа 5 — интерфейсы, аргументы main и файловый I/O

Материалы рассчитаны на совместное прохождение с презентацией. Каждый раздел содержит один крупный пример: сначала преподаватель разбирает код и просит предсказать результат, затем пример запускается и проверяется тестами.

## Структура

| Раздел | Код | Что разбираем |
|---|---|---|
| Интерфейсы | `internal/interfaces`, `cmd/01_interfaces` | неявная реализация, маленькие интерфейсы, interface value и type switch |
| Method set | `internal/methodsets`, `cmd/02_methodsets` | метод-сет `T` и `*T`, value/pointer receiver, присваивание в интерфейс |
| `io.Reader` / `io.Writer` | `internal/ioflow`, `cmd/03_io` | чтение из `strings.Reader`, запись в `bytes.Buffer`, `io.Copy`, `bufio.Scanner` |
| Аргументы `main` | `internal/cliargs`, `cmd/04_args` | `os.Args`, пользовательские аргументы с индекса 1, валидация и тестируемая `Run(args, out)` |
| Файлы | `internal/files`, `cmd/05_files` | `os.Open`, `os.Create`, `os.ReadFile`, `os.WriteFile`, `defer Close`, `errors.Is` |
| Общий пример | `internal/common`, `cmd/06_common` | интерфейс для тестируемости, файловая реализация, in-memory fake, unit- и integration-подход |

Все функции `Example()` собирают детерминированный вывод через `strings.Builder` и возвращают строку. Благодаря этому один и тот же результат проверяется unit-тестом и выводится из `cmd`.

## Запуск

```bash
make run-01_interfaces
make run-02_methodsets
make run-03_io
make run-04_args
make run-05_files
make run-06_common
make run-all
```

## Проверки

```bash
make test-unit
make test-args
make test-integration
make ci
```

## Главное правило урока

Интерфейс в Go лучше воспринимать не как «контракт, который обязан объявить реализация», а как минимальное требование вызывающего кода. Если тип имеет нужные методы, он уже реализует интерфейс неявно.
