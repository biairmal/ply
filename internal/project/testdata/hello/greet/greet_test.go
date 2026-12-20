package greet

import "testing"

func TestHello(t *testing.T) {
	for name, want := range map[string]string{"Bia": "Hello, Bia", "": "Hello, everyone"} {
		if got := Hello(name); got != want {
			t.Errorf("Hello(%q) = %q, want %q", name, got, want)
		}
	}
}
