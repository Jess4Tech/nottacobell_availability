package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"jessnuko.dev/nottacobell/availability/db/migrations"
)

var ErrRequiredVariable = errors.New("variable required but not provided")

func NewPostgresDB(lc fx.Lifecycle, log *zap.Logger) (*sql.DB, error) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		return nil, fmt.Errorf("%w: DB_DSN", ErrRequiredVariable)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Error("Failed to open database", zap.Error(err))
		return nil, fmt.Errorf("Failed to open database: %w", err)
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("Pinging database")
			return db.PingContext(ctx)
		},
		OnStop: func(ctx context.Context) error {
			log.Info("Closing database")
			return db.Close()
		},
	})

	return db, nil
}

func RunMigrations(db *sql.DB, logger *zap.Logger) error {
	sourceDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		logger.Error("Could not create iofs source driver", zap.Error(err))
		return err
	}

	dbDriver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		logger.Error("Could not create postgres driver for migration", zap.Error(err))
		return err
	}

	m, err := migrate.NewWithInstance(
		"iofs", sourceDriver,
		"postgres", dbDriver,
	)
	if err != nil {
		logger.Error("Could not create migrate instance", zap.Error(err))
		return err
	}

	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			logger.Info("Database up to date, no migrations applied")
			return nil
		}
		logger.Error("Migration failed", zap.Error(err))
		return err
	}

	logger.Info("Database migrations applied successfully")
	return nil
}

var Module = fx.Module("Database",
	fx.Provide(NewPostgresDB),
	fx.Invoke(RunMigrations),
)
