package hasher_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/hasher"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
)

func TestUserHasherMatchesOnlyThePasswordItHashed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	hash, err := hasher.UserHasher{}.Hash(ctx, "correct horse")
	if err != nil {
		t.Fatalf("Hash = %v, want no error", err)
	}

	for password, want := range map[string]bool{"correct horse": true, "a guess": false} {
		got, err := hasher.UserHasher{}.Matches(ctx, hash, password)
		if err != nil || got != want {
			t.Errorf("Matches(%q) = %v, %v; want %v", password, got, err, want)
		}
	}
}

func TestUserHasherReportsItsFailuresAsTheDomains(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	_, err := hasher.UserHasher{}.Hash(ctx, strings.Repeat("s", 73))
	if !errors.Is(err, user.ErrInternal) {
		t.Errorf("Hash of a password too long to hash = %v, want %v", err, user.ErrInternal)
	}
	_, err = hasher.UserHasher{}.Matches(ctx, "not a hash", "a guess")
	if !errors.Is(err, user.ErrInternal) {
		t.Errorf("Matches of a hash that is not one = %v, want %v", err, user.ErrInternal)
	}
}
