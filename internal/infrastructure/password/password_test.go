package password_test

import (
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/password"
)

func TestMatchesTellsAPasswordFromTheOthers(t *testing.T) {
	t.Parallel()
	hash, err := password.Hash("correct horse")
	if err != nil {
		t.Fatalf("Hash = %v, want no error", err)
	}

	for plain, want := range map[string]bool{
		"correct horse":  true,
		"Correct horse":  false,
		"correct horse ": false,
		"":               false,
	} {
		if got, err := password.Matches(hash, plain); err != nil || got != want {
			t.Errorf("Matches(%q) = %v, %v; want %v", plain, got, err, want)
		}
	}
}

func TestHashDoesNotShowThePasswordNorWhoSharesOne(t *testing.T) {
	t.Parallel()
	first, errFirst := password.Hash("correct horse")
	second, errSecond := password.Hash("correct horse")
	if errFirst != nil || errSecond != nil {
		t.Fatalf("Hash = %v and %v, want no error", errFirst, errSecond)
	}

	if strings.Contains(first, "correct horse") {
		t.Errorf("hash %q holds the password", first)
	}
	if first == second {
		t.Errorf("two users with one password both have %q", first)
	}
}

func TestAPasswordIsNeverCutShort(t *testing.T) {
	t.Parallel()
	longest := strings.Repeat("s", 72)
	hash, err := password.Hash(longest)
	if err != nil {
		t.Fatalf("Hash of 72 bytes = %v, want no error", err)
	}

	if got, err := password.Matches(hash, longest); err != nil || !got {
		t.Errorf("Matches of 72 bytes = %v, %v; want true", got, err)
	}
	if got, err := password.Matches(hash, longest+"x"); err != nil || got {
		t.Errorf("Matches with a byte more = %v, %v; want false", got, err)
	}
	if _, err := password.Hash(longest + "x"); err == nil {
		t.Error("Hash of 73 bytes gave no error")
	}
}

func TestMatchesReportsAHashThatIsNotOne(t *testing.T) {
	t.Parallel()
	if got, err := password.Matches("correct horse", "correct horse"); err == nil || got {
		t.Errorf("Matches = %v, %v; want false and an error", got, err)
	}
}
