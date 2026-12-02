package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"psychology/api/internal/platform/migrate"
	"psychology/api/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

func runMigrateCommand(args []string, logger *slog.Logger) int {
	if len(args) == 0 {
		logger.Error("missing migrate subcommand", "usage", "migrate <up|down|status|baseline|force>")
		return 1
	}

	migrationsList, err := migrate.Load(migrations.Files)
	if err != nil {
		logger.Error("failed to load embedded migrations", "error", err)
		return 1
	}
	expectedVersion := migrate.LatestVersion(migrationsList)

	poolCfg, err := loadMigrationDBConfig(os.Getenv)
	if err != nil {
		logger.Error("invalid migration database configuration", "reason", err)
		return 1
	}
	role := poolCfg.ConnConfig.User
	dbName := poolCfg.ConnConfig.Database

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		logger.Error("failed to initialize migration database pool", "role", role, "database", dbName)
		return 1
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Error("failed to connect to migration database", "role", role, "database", dbName, "error", err)
		return 1
	}

	subcommand := args[0]
	switch subcommand {
	case "up":
		res, err := migrate.Up(ctx, pool, migrationsList)
		if err != nil {
			logger.Error("migration up failed",
				"role", role,
				"database", dbName,
				"expected_version", migrate.FormatVersion(expectedVersion),
				"error", err,
			)
			return 1
		}
		logger.Info("migration up completed",
			"role", role,
			"database", dbName,
			"version_before", migrate.FormatVersion(res.VersionBefore),
			"version_after", migrate.FormatVersion(res.VersionAfter),
			"expected_version", migrate.FormatVersion(expectedVersion),
			"applied_count", len(res.Applied),
		)
		return 0

	case "down":
		steps := 1
		if len(args) > 1 {
			parsed, err := strconv.Atoi(args[1])
			if err != nil || parsed <= 0 {
				logger.Error("invalid rollback step count", "role", role, "database", dbName)
				return 1
			}
			steps = parsed
		}
		res, err := migrate.Down(ctx, pool, migrationsList, steps)
		if err != nil {
			logger.Error("migration down failed",
				"role", role,
				"database", dbName,
				"expected_version", migrate.FormatVersion(expectedVersion),
				"error", err,
			)
			return 1
		}
		logger.Info("migration down completed",
			"role", role,
			"database", dbName,
			"version_before", migrate.FormatVersion(res.VersionBefore),
			"version_after", migrate.FormatVersion(res.VersionAfter),
			"expected_version", migrate.FormatVersion(expectedVersion),
			"rolled_back_count", len(res.Applied),
		)
		return 0

	case "status":
		st, err := migrate.ReadStatus(ctx, pool, expectedVersion)
		if err != nil {
			logger.Error("migration status check failed", "role", role, "database", dbName, "error", err)
			return 1
		}
		logger.Info("migration status",
			"role", role,
			"database", dbName,
			"table_exists", st.Exists,
			"version", migrate.FormatVersion(st.Version),
			"expected_version", migrate.FormatVersion(st.ExpectedVersion),
			"dirty", st.Dirty,
			"compatible", st.Compatible,
		)
		return 0

	case "baseline":
		if len(args) < 2 {
			logger.Error("baseline requires a version number", "role", role, "database", dbName)
			return 1
		}
		version, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil || version <= 0 || version > expectedVersion {
			logger.Error("invalid baseline version", "role", role, "database", dbName, "expected_version", migrate.FormatVersion(expectedVersion))
			return 1
		}
		if err := migrate.Baseline(ctx, pool, version); err != nil {
			logger.Error("migration baseline failed", "role", role, "database", dbName, "error", err)
			return 1
		}
		logger.Info("migration baseline recorded",
			"role", role,
			"database", dbName,
			"version", migrate.FormatVersion(version),
			"expected_version", migrate.FormatVersion(expectedVersion),
		)
		return 0

	case "force":
		if len(args) < 2 {
			logger.Error("force requires a version number", "role", role, "database", dbName)
			return 1
		}
		version, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil || version < 0 || version > expectedVersion {
			logger.Error("invalid force version", "role", role, "database", dbName, "expected_version", migrate.FormatVersion(expectedVersion))
			return 1
		}
		if err := migrate.Force(ctx, pool, version); err != nil {
			logger.Error("migration force failed", "role", role, "database", dbName, "error", err)
			return 1
		}
		logger.Info("migration version forced",
			"role", role,
			"database", dbName,
			"version", migrate.FormatVersion(version),
			"expected_version", migrate.FormatVersion(expectedVersion),
		)
		return 0

	default:
		logger.Error("unknown migrate subcommand", "subcommand", subcommand)
		return 1
	}
}

func loadMigrationDBConfig(env func(string) string) (*pgxpool.Config, error) {
	get := func(key string) string { return strings.TrimSpace(env(key)) }

	var cfg *pgxpool.Config
	var err error
	if raw := get("MIGRATION_DATABASE_URL"); raw != "" {
		cfg, err = pgxpool.ParseConfig(raw)
		if err != nil {
			return nil, errors.New("MIGRATION_DATABASE_URL is invalid")
		}
	} else {
		host := get("POSTGRES_HOST")
		if host == "" {
			host = "postgres"
		}
		portRaw := get("POSTGRES_PORT")
		if portRaw == "" {
			portRaw = "5432"
		}
		portNum, err := strconv.ParseUint(portRaw, 10, 16)
		if err != nil || portNum == 0 {
			return nil, errors.New("POSTGRES_PORT is invalid")
		}
		dbName := get("POSTGRES_DB")
		user := get("POSTGRES_USER")
		password := get("PGPASSWORD")
		if dbName == "" || user == "" || password == "" {
			return nil, errors.New("MIGRATION_DATABASE_URL or POSTGRES_DB, POSTGRES_USER, and PGPASSWORD are required")
		}
		cfg, err = pgxpool.ParseConfig("")
		if err != nil {
			return nil, fmt.Errorf("build migration pool config: %w", err)
		}
		cfg.ConnConfig.Host = host
		cfg.ConnConfig.Port = uint16(portNum)
		cfg.ConnConfig.Database = dbName
		cfg.ConnConfig.User = user
		cfg.ConnConfig.Password = password
	}

	switch cfg.ConnConfig.User {
	case "", "app_user", "worker_user", "lookup_user":
		return nil, fmt.Errorf("migration connection cannot use runtime role %q", cfg.ConnConfig.User)
	}
	return cfg, nil
}
