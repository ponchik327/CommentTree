package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/logger"

	"github.com/ponchik327/CommentTree/internal/config"
	"github.com/ponchik327/CommentTree/internal/handler"
	"github.com/ponchik327/CommentTree/internal/repository"
	"github.com/ponchik327/CommentTree/internal/service"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	doMigrate := flag.Bool("migrate", false, "run database migrations and exit")
	flag.Parse()

	cfg, err := config.NewAppConfig(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.InitLogger(logger.ZapEngine, "comment-tree", "local")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to init logger: %v\n", err)
		os.Exit(1)
	}

	if *doMigrate {
		if migrErr := runMigrations(cfg.DB.DSN, log); migrErr != nil {
			log.Error("migration failed", "error", migrErr)
			os.Exit(1)
		}

		log.Info("migrations applied successfully")

		return
	}

	db, dbErr := pgxdriver.New(cfg.DB.DSN, log)
	if dbErr != nil {
		log.Error("failed to connect to database", "error", dbErr)
		os.Exit(1)
	}

	defer db.Close()

	repo := repository.New(db, cfg.Comments.PathWidth)
	svc := service.New(repo, cfg.Comments.PageLimit)
	h := handler.New(svc, log)

	mux := http.NewServeMux()
	h.Register(mux)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler:      h.Middleware(mux),
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	log.Info("server starting", "port", cfg.HTTP.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if srvErr := srv.ListenAndServe(); srvErr != nil && !errors.Is(srvErr, http.ErrServerClosed) {
			log.Error("server error", "error", srvErr)
			quit <- syscall.SIGTERM
		}
	}()

	<-quit
	log.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if shutdownErr := srv.Shutdown(ctx); shutdownErr != nil {
		log.Error("graceful shutdown failed", "error", shutdownErr)
	}
}

func runMigrations(dsn string, log logger.Logger) error {
	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}

	defer func() {
		srcErr, dbErr := m.Close()
		if srcErr != nil {
			log.Error("migrate close src", "error", srcErr)
		}

		if dbErr != nil {
			log.Error("migrate close db", "error", dbErr)
		}
	}()

	if upErr := m.Up(); upErr != nil && !errors.Is(upErr, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", upErr)
	}

	return nil
}
