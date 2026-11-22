package auth

import (
	"strings"
	"testing"
)

func TestHashPasswordUsesRandomSalt(t *testing.T) {
	const password = "a long test password"
	salt := func(hash string) string {
		return strings.Split(hash, "$")[4]
	}
	hash1 := hashPassword(password)
	hash2 := hashPassword(password)

	if salt(hash1) == salt(hash2) {
		t.Fatal("hashes for the same password used the same salt")
	}
}

func TestVerifyPassword(t *testing.T) {
	const password = "  a password with spaces  "
	storedHash := hashPassword(password)

	tests := []struct {
		name      string
		password  string
		hash      string
		wantMatch bool
		wantError bool
	}{
		{name: "correct password", password: password, hash: storedHash, wantMatch: true},
		{name: "wrong password", password: strings.TrimSpace(password), hash: storedHash},
		{name: "malformed hash", password: password, hash: "broken hash", wantError: true},
		{name: "invalid encoded hash", password: password, hash: storedHash[:strings.LastIndexByte(storedHash, '$')+1] + "!", wantError: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			match, err := verifyPassword(tc.password, tc.hash)
			if match != tc.wantMatch || (err != nil) != tc.wantError {
				t.Fatalf("verifyPassword() = (%t, %v), want match=%t and error=%t", match, err, tc.wantMatch, tc.wantError)
			}
		})
	}
}
