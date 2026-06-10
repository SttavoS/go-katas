package greet

import "testing"

func TestGreet(t *testing.T) {
	want := "Hello, Gustavo how are you doing today?"
	got := Greet("Gustavo")

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
