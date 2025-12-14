package main

import (
	"log/slog"
	"os"

	"task-managements-system/internal/config"
	"task-managements-system/internal/database"
	"task-managements-system/internal/handler"
	"task-managements-system/internal/middleware"
	"task-managements-system/internal/repository/dbrepo"
)

type application struct {
	config     *config.Config
	db         *database.DB
	handler    *handler.Handler
	middleware *middleware.Middleware
	logger     *slog.Logger
}

func main() {
	// 1. Initialize Logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// 2. Load Configuration
	cfg := config.LoadConfig()

	// 2. Connect to database
	db, err := database.ConnectPostgres(
		cfg.DB.DSN,
		cfg.DB.MaxOpenConns,
		cfg.DB.MaxIdleConns,
		cfg.DB.MaxIdleTime,
	)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.SQL.Close()

	logger.Info("database connected")

	// 3. Initialize application
	repo := dbrepo.NewPostgresRepo(db.SQL, cfg)
	m := middleware.NewMiddleware(cfg, logger)
	h := handler.NewHandler(cfg, repo, logger)

	app := &application{
		config:     cfg,
		db:         db,
		handler:    h,
		middleware: m,
		logger:     logger,
	}

	// 4. Start Server
	err = app.serve()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
