package user_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
)

// fakeRepo is an in-memory DrivenRepository, by username.
type fakeRepo struct {
	users     map[string]user.Entity
	readErr   error // what ReadByUsername fails with
	createErr error // what Create fails with
}

func (r *fakeRepo) Create(_ context.Context, u *user.Entity) error {
	if r.createErr != nil {
		return r.createErr
	}
	u.ID = len(r.users) + 1
	r.users[u.Username] = *u
	return nil
}

func (r *fakeRepo) ReadByUsername(_ context.Context, username string) (*user.Entity, error) {
	if r.readErr != nil {
		return nil, r.readErr
	}
	u, ok := r.users[username]
	if !ok {
		return nil, user.ErrNotFound
	}
	return &u, nil
}

func (r *fakeRepo) ReadByID(_ context.Context, id int) (*user.Entity, error) {
	if r.readErr != nil {
		return nil, r.readErr
	}
	for _, u := range r.users {
		if u.ID == id {
			return &u, nil
		}
	}
	return nil, user.ErrNotFound
}

// fakeHasher marks a password instead of hashing it, and counts the times it is
// asked to: each costs a real one the same.
type fakeHasher struct {
	calls int
	err   error
}

func (h *fakeHasher) Hash(_ context.Context, password string) (string, error) {
	h.calls++
	return "hash of " + password, h.err
}

func (h *fakeHasher) Matches(_ context.Context, hash, password string) (bool, error) {
	h.calls++
	return hash == "hash of "+password, h.err
}

// fakeTokens issues tokens that name their user.
type fakeTokens struct{ err error }

func (f fakeTokens) Issue(_ context.Context, userID int) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "token of " + strconv.Itoa(userID), nil
}

func (f fakeTokens) Verify(_ context.Context, token string) (int, error) {
	number, ok := strings.CutPrefix(token, "token of ")
	if !ok {
		return 0, user.ErrUnauthenticated
	}
	return strconv.Atoi(number)
}

// twoUsers returns a repository with ali and sara in it.
func twoUsers() *fakeRepo {
	return &fakeRepo{users: map[string]user.Entity{
		"ali":  {ID: 1, Username: "ali", PasswordHash: "hash of ali's secret"},
		"sara": {ID: 2, Username: "sara", PasswordHash: "hash of sara's secret"},
	}}
}

func TestLoginGivesAUserATokenOfTheirOwn(t *testing.T) {
	t.Parallel()
	users := user.NewService(twoUsers(), &fakeHasher{}, fakeTokens{})

	for username, want := range map[string]string{"ali": "token of 1", "sara": "token of 2"} {
		got, err := users.Login(context.Background(), username, username+"'s secret")
		if err != nil || got != want {
			t.Errorf("Login(%s) = %q, %v; want %q", username, got, err, want)
		}
	}
}

func TestLoginAnswersAWrongPasswordAndAnUnknownUserAlike(t *testing.T) {
	t.Parallel()
	tests := map[string]struct{ username, password string }{
		"wrong password":          {"ali", "guess"},
		"another user's password": {"ali", "sara's secret"},
		"no password":             {"ali", ""},
		"unknown user":            {"reza", "ali's secret"},
		"no user":                 {"", "ali's secret"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			hasher := &fakeHasher{}

			token, err := user.NewService(twoUsers(), hasher, fakeTokens{}).
				Login(context.Background(), tc.username, tc.password)

			if !errors.Is(err, user.ErrWrongCredentials) || token != "" {
				t.Errorf("Login = %q, %v; want no token, %v", token, err, user.ErrWrongCredentials)
			}
			// an answer that comes sooner would tell which usernames exist
			if hasher.calls != 1 {
				t.Errorf("hashed %d times, want once whatever is wrong", hasher.calls)
			}
		})
	}
}

func TestLoginDoesNotCallAFailureOfTheAppWrongCredentials(t *testing.T) {
	t.Parallel()
	down := twoUsers()
	down.readErr = user.ErrInternal
	tests := map[string]*user.Service{
		"users cannot be read": user.NewService(down, &fakeHasher{}, fakeTokens{}),
		"hash cannot be checked": user.NewService(
			twoUsers(), &fakeHasher{err: user.ErrInternal}, fakeTokens{}),
		"token cannot be issued": user.NewService(
			twoUsers(), &fakeHasher{}, fakeTokens{err: user.ErrInternal}),
	}
	for name, users := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			token, err := users.Login(context.Background(), "ali", "ali's secret")
			if !errors.Is(err, user.ErrInternal) || token != "" {
				t.Errorf("Login = %q, %v; want no token, %v", token, err, user.ErrInternal)
			}
		})
	}
}

func TestEnsureAdminCreatesAnAdminWhoCanLogIn(t *testing.T) {
	t.Parallel()
	repo := twoUsers()
	users := user.NewService(repo, &fakeHasher{}, fakeTokens{})

	if err := users.EnsureAdmin(context.Background(), "root", "root's secret"); err != nil {
		t.Fatalf("EnsureAdmin = %v, want no error", err)
	}

	want := user.Entity{
		ID: 3, Username: "root", PasswordHash: "hash of root's secret", Role: user.AdminRole,
	}
	if got := repo.users["root"]; got != want {
		t.Errorf("stored %+v, want %+v", got, want)
	}
	if _, err := users.Login(context.Background(), "root", "root's secret"); err != nil {
		t.Errorf("Login = %v, want no error", err)
	}
}

func TestEnsureAdminLeavesAUserWhoIsThereAlone(t *testing.T) {
	t.Parallel()
	repo := twoUsers()
	before := repo.users["ali"]

	err := user.NewService(repo, &fakeHasher{}, fakeTokens{}).
		EnsureAdmin(context.Background(), "ali", "a new secret")
	if err != nil {
		t.Fatalf("EnsureAdmin = %v, want no error", err)
	}

	if got := repo.users["ali"]; got != before || len(repo.users) != 2 {
		t.Errorf("users are %+v, want them as they were", repo.users)
	}
}

func TestEnsureAdminLetsAnotherInstanceCreateTheAdminFirst(t *testing.T) {
	t.Parallel()
	repo := twoUsers()
	repo.createErr = user.ErrDuplicate

	err := user.NewService(repo, &fakeHasher{}, fakeTokens{}).
		EnsureAdmin(context.Background(), "root", "root's secret")
	if err != nil {
		t.Errorf("EnsureAdmin = %v, want no error", err)
	}
}

func TestEnsureAdminRefusesAUserWhoBreaksTheRules(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		username, password string
		want               error
	}{
		"no username":       {"", "root's secret", user.ErrInvalidUsername},
		"blank username":    {"  ", "root's secret", user.ErrInvalidUsername},
		"no password":       {"root", "", user.ErrInvalidPassword},
		"short password":    {"root", "1234567", user.ErrInvalidPassword},
		"short in letters":  {"root", "ééééééé", user.ErrInvalidPassword},
		"too long password": {"root", strings.Repeat("s", 73), user.ErrInvalidPassword},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			repo := twoUsers()

			err := user.NewService(repo, &fakeHasher{}, fakeTokens{}).
				EnsureAdmin(context.Background(), tc.username, tc.password)

			if !errors.Is(err, tc.want) {
				t.Errorf("EnsureAdmin = %v, want %v", err, tc.want)
			}
			if len(repo.users) != 2 {
				t.Errorf("users are %+v, want none added", repo.users)
			}
		})
	}
}

func TestEnsureAdminAcceptsTheShortestAndTheLongestPassword(t *testing.T) {
	t.Parallel()
	for _, password := range []string{"12345678", strings.Repeat("s", 72)} {
		err := user.NewService(twoUsers(), &fakeHasher{}, fakeTokens{}).
			EnsureAdmin(context.Background(), "root", password)
		if err != nil {
			t.Errorf("EnsureAdmin with %d characters = %v, want no error", len(password), err)
		}
	}
}

func TestEnsureAdminReportsAFailureOfTheApp(t *testing.T) {
	t.Parallel()
	unread, unwritten := twoUsers(), twoUsers()
	unread.readErr, unwritten.createErr = user.ErrInternal, user.ErrInternal
	tests := map[string]*user.Service{
		"users cannot be read": user.NewService(unread, &fakeHasher{}, fakeTokens{}),
		"password cannot be hashed": user.NewService(
			twoUsers(), &fakeHasher{err: user.ErrInternal}, fakeTokens{}),
		"user cannot be stored": user.NewService(unwritten, &fakeHasher{}, fakeTokens{}),
	}
	for name, users := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := users.EnsureAdmin(context.Background(), "root", "root's secret")
			if !errors.Is(err, user.ErrInternal) {
				t.Errorf("EnsureAdmin = %v, want %v", err, user.ErrInternal)
			}
		})
	}
}

// anAdmin returns a repository with two users in it: 1 is an admin, 2 is not.
func anAdmin() *fakeRepo {
	return &fakeRepo{users: map[string]user.Entity{
		"ali":  {ID: 1, Username: "ali", Role: user.AdminRole},
		"sara": {ID: 2, Username: "sara", Role: user.UserRole},
	}}
}

func TestAuthorizeAdminLetsAnAdminIn(t *testing.T) {
	t.Parallel()
	err := user.NewService(anAdmin(), &fakeHasher{}, fakeTokens{}).
		AuthorizeAdmin(context.Background(), "token of 1")
	if err != nil {
		t.Errorf("AuthorizeAdmin = %v, want no error", err)
	}
}

func TestAuthorizeAdminKeepsEveryoneElseOut(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		token string
		want  error
	}{
		"no token":                    {"", user.ErrUnauthenticated},
		"a token that is not one":     {"1", user.ErrUnauthenticated},
		"a user who is there no more": {"token of 9", user.ErrUnauthenticated},
		"a user who is not an admin":  {"token of 2", user.ErrNotAdmin},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := user.NewService(anAdmin(), &fakeHasher{}, fakeTokens{}).
				AuthorizeAdmin(context.Background(), tc.token)
			if !errors.Is(err, tc.want) {
				t.Errorf("AuthorizeAdmin(%q) = %v, want %v", tc.token, err, tc.want)
			}
		})
	}
}

func TestAnAdminWhoIsOneNoMoreIsKeptOutAtOnce(t *testing.T) {
	t.Parallel()
	repo := anAdmin()
	users := user.NewService(repo, &fakeHasher{}, fakeTokens{})
	if err := users.AuthorizeAdmin(context.Background(), "token of 1"); err != nil {
		t.Fatalf("AuthorizeAdmin of an admin = %v, want no error", err)
	}

	repo.users["ali"] = user.Entity{ID: 1, Username: "ali", Role: user.UserRole}

	err := users.AuthorizeAdmin(context.Background(), "token of 1")
	if !errors.Is(err, user.ErrNotAdmin) {
		t.Errorf("AuthorizeAdmin with the same token = %v, want %v", err, user.ErrNotAdmin)
	}
}

func TestAuthorizeAdminDoesNotBlameTheTokenForAFailureOfTheApp(t *testing.T) {
	t.Parallel()
	repo := anAdmin()
	repo.readErr = user.ErrInternal

	err := user.NewService(repo, &fakeHasher{}, fakeTokens{}).
		AuthorizeAdmin(context.Background(), "token of 1")
	if !errors.Is(err, user.ErrInternal) {
		t.Errorf("AuthorizeAdmin = %v, want %v", err, user.ErrInternal)
	}
}
