// cmd/api/main.go
package main

import (
	"context"
	"database/sql"
	internalLogger "github.com/thethan/golfscore/internal/log"
	"github.com/thethan/golfscore/internal/user"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/thethan/golfscore/internal/config"
	"github.com/thethan/golfscore/internal/db"
	"github.com/thethan/golfscore/internal/httpserver"
	glog "github.com/thethan/golfscore/internal/log"
	"github.com/thethan/golfscore/internal/rounds"
	"github.com/thethan/golfscore/internal/voice"
	"github.com/thethan/golfscore/internal/voiceevents"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logger := internalLogger.New(os.Getenv("ENVIRONMENT"))
	pool, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("db_open_error", "error", err)
	}
	defer pool.Close()

	// Run migrations using golang-migrate.
	direction := os.Getenv("MIGRATE_DIRECTION") // "up" (default) or "down"
	if direction == "" {
		direction = "up"
	}
	if err := runMigrations(pool, cfg.DatabaseURL, direction, logger); err != nil {
		logger.Fatal("migration_error", "error", err, "direction", direction)
	}

	ctx := context.Background()

	roundRepo := rounds.NewPostgresRepository(pool)
	voiceEventRepo := voiceevents.NewPostgresRepository(pool)

	voiceParser := voice.NewParser()
	roundService := rounds.NewService(roundRepo)
	voiceEventService := voiceevents.NewService(voiceEventRepo, voiceParser, roundService)
	userStore := user.NewUserStore(logger, pool)

	srv := httpserver.New(logger, cfg, roundService, voiceEventService, userStore)

	go func() {
		if err := srv.Start(); err != nil {
			logger.Fatal("http_server_error", "error", err)
		}
	}()

	logger.Info("server_started", "addr", cfg.HTTPAddr)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := srv.Stop(ctx); err != nil {
		logger.Error("server_shutdown_error", "error", err)
	}

	logger.Info("shutdown_complete")
}

// runMigrations uses golang-migrate with the file:// source pointing at
// the ./migrations directory inside the container.
func runMigrations(dbConn *sql.DB, dbURL, direction string, logger *glog.Logger) error {
	driver, err := postgres.WithInstance(dbConn, &postgres.Config{})
	if err != nil {
		return err
	}

	// migrations directory is relative to the working dir inside the container:
	// e.g. /app/migrations
	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres",
		driver,
	)
	if err != nil {
		return err
	}

	switch direction {
	case "down":
		// Roll back a single migration step
		err = m.Steps(-1)
	case "up":
		fallthrough
	default:
		err = m.Up()
	}

	if err == migrate.ErrNoChange {
		logger.Info("migrations_up_to_date")
		return nil
	}
	return err
}
