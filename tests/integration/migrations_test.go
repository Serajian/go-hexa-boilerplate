//go:build integration

package integration

import "testing"

func TestADatabaseThatIsNotBehindTheAppIsAccepted(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]string{
		"just migrated":            `SELECT 1`,
		"migrated by a newer copy": `UPDATE schema_migrations SET version = version + 1`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := checkMigratedAfter(t, change); err != nil {
				t.Errorf("CheckMigrated: %v, want no error", err)
			}
		})
	}
}

func TestADatabaseTheAppCannotWorkOnIsRefused(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]string{
		"never migrated":         `DROP TABLE schema_migrations`,
		"no migration finished":  `DELETE FROM schema_migrations`,
		"one migration behind":   `UPDATE schema_migrations SET version = version - 1`,
		"a migration broke down": `UPDATE schema_migrations SET dirty = true`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := checkMigratedAfter(t, change); err == nil {
				t.Error("CheckMigrated returned no error, want one that stops the app")
			}
		})
	}
}

// checkMigratedAfter runs change, some SQL, on a migrated database and answers
// what CheckMigrated says about it.
func checkMigratedAfter(t *testing.T, change string) error {
	t.Helper()
	db := newDB(t)
	pg, err := db.Postgres()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pg.ExecContext(t.Context(), change); err != nil {
		t.Fatal(err)
	}
	return db.CheckMigrated(t.Context())
}

func TestADatabaseCanBeMigratedAgain(t *testing.T) {
	t.Parallel()
	if err := newDB(t).Migrate(t.Context()); err != nil {
		t.Errorf("Migrate a second time: %v, want no error", err)
	}
}
