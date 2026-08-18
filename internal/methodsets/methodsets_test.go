package methodsets

import "testing"

func TestUseLabeler(t *testing.T) {
	if got := UseLabeler(Account{ID: 1, Owner: "A"}); got != "account#1:A" {
		t.Fatalf("got %q", got)
	}
	if got := UseLabeler(&Account{ID: 2, Owner: "B"}); got != "account#2:B" {
		t.Fatalf("got %q", got)
	}
}

func TestUseRenamer(t *testing.T) {
	a := &Account{ID: 1, Owner: "old"}
	UseRenamer(a, "new")
	if a.Owner != "new" {
		t.Fatalf("rename did not mutate original: %#v", a)
	}
}

func TestMethodSetChecks(t *testing.T) {
	value := Account{}
	pointer := &Account{}
	if !IsLabeler(value) || IsRenamer(value) {
		t.Fatalf("unexpected value method set")
	}
	if !IsLabeler(pointer) || !IsRenamer(pointer) {
		t.Fatalf("unexpected pointer method set")
	}
}

func TestNilPointerReceiver(t *testing.T) {
	var a *Account
	a.Rename("ignored")
	if a != nil {
		t.Fatal("nil receiver must stay nil")
	}
}

func TestExample(t *testing.T) {
	want := "value label: account#10:Maria\n" +
		"pointer label: account#20:Alex\n" +
		"value implements Labeler=true Renamer=false\n" +
		"pointer implements Labeler=true Renamer=true\n" +
		"after direct pointer method: account#10:Masha\n" +
		"after interface rename: account#20:Alexander"
	if got := Example(); got != want {
		t.Fatalf("unexpected output:\n\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}
