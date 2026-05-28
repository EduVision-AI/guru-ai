package utils

import "testing"

func TestCN(t *testing.T) {
	got := CN("  one  ", "", "two", "   ", "three")
	want := "one two three"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
