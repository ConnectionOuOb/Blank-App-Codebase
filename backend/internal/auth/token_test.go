package auth

import (
	"net/http"
	"testing"
)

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
	if TokenOK("short", "much-longer-token-value") {
		t.Fatal("different length tokens should fail")
	}
}

func TestBearerOK(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	if BearerOK(req, "secret") {
		t.Fatal("missing header must fail")
	}
	req.Header.Set("Authorization", "Bearer secret")
	if !BearerOK(req, "secret") {
		t.Fatal("matching bearer token should pass")
	}
	req.Header.Set("Authorization", "Bearer other")
	if BearerOK(req, "secret") {
		t.Fatal("wrong bearer token must fail")
	}
}
