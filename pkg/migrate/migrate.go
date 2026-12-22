package migrate

import (
	"errors"
	"fmt"
	"time"

	"github.com/Projectoutlast/ypracticum-metrics/migrations"
	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5/pgxpool"

	// migrate tools
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

type logger interface {
	Info(msg string, args ...any)
}

const (
	_defaultAttempts = 20
	_defaultTimeout  = time.Second
)

func Run(databaseDSN string, lg logger) error {
	cfg, err := pgxpool.ParseConfig(databaseDSN)
	if err != nil {
		return fmt.Errorf("migrate - Run - pgxpool.ParseConfig: %w", err)
	}

	var (
		attempts = _defaultAttempts
		m        *migrate.Migrate
	)

	for attempts > 0 {
		source, sourceErr := iofs.New(migrations.FS, ".")
		if sourceErr != nil {
			return fmt.Errorf("migrate - Initialization - iofs.New: %w", sourceErr)
		}

		m, err = migrate.NewWithSourceInstance(
			"iofs", source, cfg.ConnConfig.ConnString(),
		)
		if err == nil {
			break
		}

		lg.Info(
			"Migrate: initialization failed",
			"attempts left", attempts,
			"error", err,
		)

		attempts--

		if attempts > 0 {
			time.Sleep(_defaultTimeout)
		}
	}

	if err != nil {
		return fmt.Errorf("migrate - Initialization - migrate.NewWithSourceInstance: %w", err)
	}

	defer m.Close()

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate - Initialization - m.Up(): %w", err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		lg.Info("Migrate: no change")

		return nil
	}

	lg.Info("Migrate: up success")

	return nil
}
