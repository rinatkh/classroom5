package interfaces

import (
	"fmt"
	"strings"
)

type Notifier interface {
	Notify(message string) string
}

type Formatter interface {
	Format() string
}

type EmailNotifier struct {
	Address string
}

func (n EmailNotifier) Notify(message string) string {
	return fmt.Sprintf("email:%s:%s", n.Address, message)
}

type TelegramNotifier struct {
	ChatID string
}

func (n TelegramNotifier) Notify(message string) string {
	return fmt.Sprintf("telegram:%s:%s", n.ChatID, message)
}

type Event struct {
	ID   int
	Name string
}

func (e Event) Format() string {
	return fmt.Sprintf("event#%d:%s", e.ID, e.Name)
}

var _ Notifier = EmailNotifier{}
var _ Notifier = TelegramNotifier{}
var _ Formatter = Event{}

func Deliver(n Notifier, message string) string {
	return n.Notify(message)
}

func DeliverAll(n Notifier, messages []string) []string {
	result := make([]string, 0, len(messages))
	for _, message := range messages {
		result = append(result, n.Notify(message))
	}
	return result
}

func FormatAll(items []Formatter) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, item.Format())
	}
	return result
}

func Describe(v any) string {
	switch value := v.(type) {
	case nil:
		return "nil"
	case Notifier:
		return "notifier: " + value.Notify("ping")
	case Formatter:
		return "formatter: " + value.Format()
	case string:
		return "string: " + value
	default:
		return fmt.Sprintf("unknown: %T", value)
	}
}

func Example() string {
	var out strings.Builder

	// Тема: реализация интерфейса в Go неявная. EmailNotifier нигде не пишет implements,
	// но у него есть метод Notify(message string) string, поэтому он подходит под Notifier.
	email := EmailNotifier{Address: "team@example.com"}
	telegram := TelegramNotifier{ChatID: "go-core"}
	fmt.Fprintf(&out, "email: %s\n", Deliver(email, "lesson-5"))
	fmt.Fprintf(&out, "telegram: %s\n", Deliver(telegram, "lesson-5"))

	// Тема: интерфейс должен быть маленьким и описывать то, что нужно вызывающему коду.
	// DeliverAll знает только про Notify и не зависит от конкретного транспорта.
	delivered := DeliverAll(email, []string{"one", "two"})
	fmt.Fprintf(&out, "batch: %s\n", strings.Join(delivered, ","))

	// Тема: другой интерфейс можно реализовать тем же типом или отдельным типом без явной связи.
	events := []Formatter{Event{ID: 10, Name: "created"}, Event{ID: 20, Name: "paid"}}
	fmt.Fprintf(&out, "events: %s\n", strings.Join(FormatAll(events), ","))

	// Тема: interface value хранит динамический тип и динамическое значение.
	// Type switch читает динамический тип и выбирает ветку во время выполнения.
	fmt.Fprintf(&out, "describe notifier: %s\n", Describe(email))
	fmt.Fprintf(&out, "describe formatter: %s\n", Describe(Event{ID: 30, Name: "shipped"}))
	fmt.Fprintf(&out, "describe string: %s", Describe("plain"))

	return out.String()
}
