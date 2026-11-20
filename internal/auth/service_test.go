package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
)

type userCreatorFunc func(context.Context, string, string, string, string) (int64, error)

func (f userCreatorFunc) CreateUser(ctx context.Context, name, username, email, hash string) (int64, error) {
	return f(ctx, name, username, email, hash)
}

func TestRegisterSavesNormalizedUserAndSaltedPassword(t *testing.T) {
	input := RegisterInput{
		Name:     "  Дарья  ",
		Username: "  DariaDev  ",
		Email:    "  HelloWorld@Example.COM  ",
		Password: " a password with spaces ",
	}

	var hashes []string
	repo := userCreatorFunc(func(_ context.Context, name, username, email, hash string) (int64, error) {
		if name != "Дарья" || username != "dariadev" || email != "HelloWorld@example.com" {
			t.Fatalf("unexpected fields: %q, %q, %q", name, username, email)
		}
		hashes = append(hashes, hash)
		return 42, nil
	})
	service := NewService(repo)

	for range 2 {
		id, err := service.Register(t.Context(), input)
		if err != nil || id != 42 {
			t.Fatalf("Register returned (%d, %v), want (42, nil)", id, err)
		}
	}

	if hashes[0] == hashes[1] {
		t.Fatal("same password produced identical stored hashes")
	}
	parts := strings.Split(hashes[0], "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=19456,t=2,p=1" {
		t.Fatal("unexpected password hash format")
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != 16 {
		t.Fatal("invalid password salt")
	}
	wantKey := argon2.IDKey([]byte(input.Password), salt, 2, 19*1024, 1, 32)
	if parts[5] != base64.RawStdEncoding.EncodeToString(wantKey) {
		t.Fatal("stored hash does not match the original password")
	}
}

func TestRegisterRejectsInvalidInputBeforeSaving(t *testing.T) {
	repo := userCreatorFunc(func(context.Context, string, string, string, string) (int64, error) {
		t.Fatal("invalid data reached the repository")
		return 0, nil
	})
	service := NewService(repo)
	input := RegisterInput{
		Name: "Дарья", Username: "dariadev", Email: "daria@example.com", Password: "a long password",
	}
	for _, change := range []func(*RegisterInput){
		func(input *RegisterInput) { input.Name = strings.Repeat("я", 101) },
		func(input *RegisterInput) { input.Username = " \t " },
		func(input *RegisterInput) { input.Email = "Name <daria@example.com>" },
		func(input *RegisterInput) { input.Password = "short" },
	} {
		invalid := input
		change(&invalid)
		if _, err := service.Register(t.Context(), invalid); !errors.Is(err, ErrInvalidRegistration) {
			t.Fatalf("Register returned %v, want ErrInvalidRegistration", err)
		}
	}
}
