//go:build integration

package integration

import (
	"errors"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/repository"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

func newUsers(t *testing.T, db *registry.DBRegistry) *repository.UserRepository {
	t.Helper()
	users, err := repository.NewUserRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	return users
}

// wantUser checks that got is a live user with the fields of want.
func wantUser(t *testing.T, got *user.Entity, err error, want *user.Entity) {
	t.Helper()
	if err != nil {
		t.Errorf("got error %v, want user %+v", err, want)
		return
	}
	same := got.ID == want.ID && got.Username == want.Username &&
		got.PasswordHash == want.PasswordHash && got.Role == want.Role
	if !same || got.IAT == nil || got.UAT == nil || got.DAT != nil {
		t.Errorf("got %+v, want a live user with the fields of %+v", got, want)
	}
}

func TestAUserIsReadAsTheyWereCreated(t *testing.T) {
	t.Parallel()
	users := newUsers(t, newDB(t))
	all := []*user.Entity{
		{Username: "ali", PasswordHash: "hash-1", Role: user.AdminRole},
		{Username: "sara", PasswordHash: "hash-2", Role: user.UserRole},
	}
	for _, u := range all {
		if err := users.Create(t.Context(), u); err != nil {
			t.Fatalf("Create(%s) = %v", u.Username, err)
		}
	}

	for _, want := range all {
		got, err := users.ReadByID(t.Context(), want.ID)
		wantUser(t, got, err, want)
		got, err = users.ReadByUsername(t.Context(), want.Username)
		wantUser(t, got, err, want)
	}
}

func TestTwoUsersNeverHaveTheSameUsername(t *testing.T) {
	t.Parallel()
	users := newUsers(t, newDB(t))
	first := &user.Entity{Username: "ali", PasswordHash: "hash-1", Role: user.AdminRole}
	if err := users.Create(t.Context(), first); err != nil {
		t.Fatalf("Create = %v", err)
	}

	second := &user.Entity{Username: "ali", PasswordHash: "hash-2", Role: user.UserRole}
	if err := users.Create(t.Context(), second); !errors.Is(err, user.ErrDuplicate) {
		t.Errorf("Create of a second ali = %v, want ErrDuplicate", err)
	}

	got, err := users.ReadByUsername(t.Context(), "ali")
	wantUser(t, got, err, first)
}

func TestAUserWhoWasNeverCreatedIsNotFound(t *testing.T) {
	t.Parallel()
	users := newUsers(t, newDB(t))

	if _, err := users.ReadByID(t.Context(), 1); !errors.Is(err, user.ErrNotFound) {
		t.Errorf("ReadByID = %v, want ErrNotFound", err)
	}
	if _, err := users.ReadByUsername(t.Context(), "ali"); !errors.Is(err, user.ErrNotFound) {
		t.Errorf("ReadByUsername = %v, want ErrNotFound", err)
	}
}

func TestADeletedUserIsGoneAndDoesNotBlockANewOne(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	users := newUsers(t, db)
	old := &user.Entity{Username: "ali", PasswordHash: "hash-1", Role: user.AdminRole}
	if err := users.Create(t.Context(), old); err != nil {
		t.Fatalf("Create = %v", err)
	}
	// the app has no way to delete a user yet
	pg, err := db.Postgres()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pg.ExecContext(t.Context(), "UPDATE users SET d_at = now()"); err != nil {
		t.Fatal(err)
	}

	if _, err = users.ReadByID(t.Context(), old.ID); !errors.Is(err, user.ErrNotFound) {
		t.Errorf("ReadByID of a deleted user = %v, want ErrNotFound", err)
	}
	if _, err = users.ReadByUsername(t.Context(), "ali"); !errors.Is(err, user.ErrNotFound) {
		t.Errorf("ReadByUsername of a deleted user = %v, want ErrNotFound", err)
	}
	next := &user.Entity{Username: "ali", PasswordHash: "hash-2", Role: user.UserRole}
	if err = users.Create(t.Context(), next); err != nil {
		t.Errorf("Create after the first ali was deleted = %v", err)
	}
}
