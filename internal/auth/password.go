package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memoryKiB    = 19 * 1024
	iterations   = 2
	parallelism  = 1
	keyLength    = 32
	saltLength   = 16
	paramsFormat = "m=%d,t=%d,p=%d"
)

func hashPassword(password string) string {
	var salt [saltLength]byte
	rand.Read(salt[:])
	key := argon2.IDKey([]byte(password), salt[:], iterations, memoryKiB, parallelism, keyLength)

	return fmt.Sprintf("$argon2id$v=%d$%s$%s$%s",
		argon2.Version, fmt.Sprintf(paramsFormat, memoryKiB, iterations, parallelism),
		base64.RawStdEncoding.EncodeToString(salt[:]),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

func verifyPassword(password, storedHash string) (bool, error) {
	parts := strings.Split(storedHash, "$")
	if len(parts) != 6 || parts[0] != "" ||
		parts[1] != "argon2id" ||
		parts[2] != fmt.Sprintf("v=%d", argon2.Version) ||
		parts[3] != fmt.Sprintf(paramsFormat, memoryKiB, iterations, parallelism) {
		return false, fmt.Errorf("invalid or unsupported password hash format")
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != saltLength {
		return false, fmt.Errorf("invalid password salt")
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expectedHash) != keyLength {
		return false, fmt.Errorf("invalid password hash")
	}

	actualHash := argon2.IDKey([]byte(password), salt, iterations, memoryKiB, parallelism, keyLength)
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
