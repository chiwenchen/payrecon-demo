package database

import (
	"errors"
	"fmt"
	"io/fs"
	neturl "net/url"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // registers the pgx5 scheme
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

const migrateScheme = "pgx5"

// Migrate applies every pending up migration and returns the resulting version.
// Running it again when nothing is pending is not an error.
func Migrate(url string, migrations fs.FS) (version uint, err error) {
	target, err := neturl.Parse(url)
	if err != nil {
		// The parse error quotes the URL, which contains the password.
		return 0, errors.New("migrate: invalid database URL")
	}
	target.Scheme = migrateScheme

	source, err := iofs.New(migrations, ".")
	if err != nil {
		return 0, fmt.Errorf("read migrations: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, target.String())
	if err != nil {
		return 0, fmt.Errorf("open migrations: %w", errors.Join(err, source.Close()))
	}
	defer func() {
		sourceErr, dbErr := m.Close()
		if closeErr := errors.Join(sourceErr, dbErr); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close migrations: %w", closeErr))
		}
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, fmt.Errorf("apply migrations: %w", err)
	}
	version, _, err = m.Version()
	if err != nil {
		return 0, fmt.Errorf("read migration version: %w", err)
	}
	return version, nil
}
