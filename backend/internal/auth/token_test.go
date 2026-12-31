package auth

import "testing"

func TestTokenOK(t *testing.T) {
	if TokenOK("abc", "abc") != true {
		t.Fatal("matching tokens should pass")
	}
	if TokenOK("abc", "abd") {
		t.Fatal("mismatched tokens should fail")
	}
	if TokenOK("abc", "") {
		t.Fatal("empty expected token must fail closed")
	}
}
