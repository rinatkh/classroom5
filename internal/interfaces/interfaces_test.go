package interfaces

import (
	"reflect"
	"testing"
)

func TestDeliver(t *testing.T) {
	got := Deliver(EmailNotifier{Address: "a@b"}, "hello")
	if got != "email:a@b:hello" {
		t.Fatalf("got %q", got)
	}
}

func TestDeliverAll(t *testing.T) {
	got := DeliverAll(TelegramNotifier{ChatID: "chat"}, []string{"a", "b"})
	want := []string{"telegram:chat:a", "telegram:chat:b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestFormatAll(t *testing.T) {
	got := FormatAll([]Formatter{Event{ID: 1, Name: "one"}, Event{ID: 2, Name: "two"}})
	want := []string{"event#1:one", "event#2:two"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestDescribe(t *testing.T) {
	tests := map[string]struct {
		in   any
		want string
	}{
		"nil":       {nil, "nil"},
		"notifier":  {EmailNotifier{Address: "dev@go"}, "notifier: email:dev@go:ping"},
		"formatter": {Event{ID: 7, Name: "done"}, "formatter: event#7:done"},
		"string":    {"abc", "string: abc"},
		"unknown":   {42, "unknown: int"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := Describe(tt.in); got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestExample(t *testing.T) {
	want := "email: email:team@example.com:lesson-5\n" +
		"telegram: telegram:go-core:lesson-5\n" +
		"batch: email:team@example.com:one,email:team@example.com:two\n" +
		"events: event#10:created,event#20:paid\n" +
		"describe notifier: notifier: email:team@example.com:ping\n" +
		"describe formatter: formatter: event#30:shipped\n" +
		"describe string: string: plain"
	if got := Example(); got != want {
		t.Fatalf("unexpected output:\n\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}
