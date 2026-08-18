package methodsets

import (
	"fmt"
	"strings"
)

type Labeler interface {
	Label() string
}

type Renamer interface {
	Rename(name string)
}

type Account struct {
	ID    int
	Owner string
}

func (a Account) Label() string {
	return fmt.Sprintf("account#%d:%s", a.ID, a.Owner)
}

func (a *Account) Rename(name string) {
	if a == nil {
		return
	}
	a.Owner = name
}

func UseLabeler(l Labeler) string {
	return l.Label()
}

func UseRenamer(r Renamer, name string) {
	r.Rename(name)
}

func IsLabeler(v any) bool {
	_, ok := v.(Labeler)
	return ok
}

func IsRenamer(v any) bool {
	_, ok := v.(Renamer)
	return ok
}

func Example() string {
	var out strings.Builder

	// Тема: метод с value receiver входит в method set и T, и *T.
	value := Account{ID: 10, Owner: "Maria"}
	pointer := &Account{ID: 20, Owner: "Alex"}
	fmt.Fprintf(&out, "value label: %s\n", UseLabeler(value))
	fmt.Fprintf(&out, "pointer label: %s\n", UseLabeler(pointer))

	// Тема: метод с pointer receiver входит только в method set *T.
	// Поэтому Account как значение не реализует Renamer, а *Account реализует.
	fmt.Fprintf(&out, "value implements Labeler=%t Renamer=%t\n", IsLabeler(value), IsRenamer(value))
	fmt.Fprintf(&out, "pointer implements Labeler=%t Renamer=%t\n", IsLabeler(pointer), IsRenamer(pointer))

	// Тема: при обычном вызове компилятор может взять адрес адресуемой переменной.
	value.Rename("Masha")
	fmt.Fprintf(&out, "after direct pointer method: %s\n", value.Label())

	// Тема: через интерфейс работает только то, что есть в method set динамического типа.
	UseRenamer(pointer, "Alexander")
	fmt.Fprintf(&out, "after interface rename: %s", pointer.Label())

	return out.String()
}
