package hello

import (
	"testing"
)

func TestHello(t *testing.T) {

	t.Run("saying hi to people", func(t *testing.T) {
		got := Hello("Maria")
		want := "Hello Maria"
		assertCorrectMessage(t, got, want)	
	})

	t.Run("empty string default to 'Go'", func(t *testing.T) {
		got := Hello("")
		want := "Hello Go"
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
