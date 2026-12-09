package kv

import "testing"

func TestValidPath(t *testing.T) {
	for _, value := range []string{"store", "Team-1/key_2", "A", "123", "a/b/c"} {
		if !validPath(value) {
			t.Fatalf("valid path rejected: %q", value)
		}
	}
	for _, value := range []string{"", "/", "/a", "a/", "a//b", ".", "..", "a/../b", "a.b", "a b", "a\tb", "a\nb", "a?b", "a#b", "a%b", "a\\b", "ключ", "a\x00b"} {
		if validPath(value) {
			t.Fatalf("invalid path accepted: %q", value)
		}
	}
}
