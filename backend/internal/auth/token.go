package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

func BearerOK(r *http.Request, expected string) bool {
	header := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return TokenOK("", expected)
	}
	return TokenOK(strings.TrimSpace(header[len(prefix):]), expected)
}

func TokenOK(provided, expected string) bool {
	if expected == "" {
		return false
	}
	left := sha256.Sum256([]byte(provided))
	right := sha256.Sum256([]byte(expected))
	return subtle.ConstantTimeCompare(left[:], right[:]) == 1
}
