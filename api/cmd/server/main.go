package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"pracujta/internal/employers"
	"pracujta/internal/jobs"
	"pracujta/internal/platform/httpserver"
	"pracujta/internal/platform/logger"
	"pracujta/internal/platform/pg"
	"pracujta/internal/platform/publicid"
	"pracujta/internal/platform/uuid"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server exited", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	l, err := logger.New(os.Stdout, cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}
	slog.SetDefault(l)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pg.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	uuidGen := uuid.NewGenerator()
	publicIDGen := publicid.NewGenerator()
	// One pool serves every module. Each module gets its own pg.NewDB, because
	// the transaction in a context belongs to the DB that started it.
	employersDB := pg.NewDB(pool)
	jobsDB := pg.NewDB(pool)

	employersModule := employers.NewModule(employersDB, uuidGen, publicIDGen)

	employerClient := jobs.NewEmployerClient(employersModule.Bridge)
	jobsModule := jobs.NewModule(jobsDB, employerClient, uuidGen, publicIDGen)

	httpAddr := net.JoinHostPort(cfg.HTTPHost, strconv.Itoa(int(cfg.HTTPPort)))
	srv := httpserver.New(httpAddr, routes(jobsModule, employersModule))

	return httpserver.Run(ctx, srv)
}
