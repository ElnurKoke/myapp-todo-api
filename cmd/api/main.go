package main

import (
	"context"
	"log"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"todo/internal/config"
	httpmiddleware "todo/internal/delivery/http/middleware"
	httprouter "todo/internal/delivery/http/router"
	"todo/internal/infrastructure/db"
	"todo/internal/infrastructure/logger"
	postgresrepo "todo/internal/repository/postgres"
	todousecase "todo/internal/usecase/todo"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load error: %v", err)
	}
	log := logger.New(cfg.Env)

	dbCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(dbCtx, cfg.PG.URL)
	if err != nil {
		log.Error("failed to connect postgres", slog.Any("error", err))
		return
	}
	defer pool.Close()

	migrationCtx, migrationCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer migrationCancel()
	if err := db.RunMigrations(migrationCtx, pool, "migrations"); err != nil {
		log.Error("failed to run migrations", slog.Any("error", err), slog.String("dir", "migrations"))
		return
	}

	repo := postgresrepo.NewTodoRepository(pool)
	service := todousecase.NewService(repo)

	engine := gin.New()
	engine.Use(gin.Recovery(), httpmiddleware.JWTMiddleware(cfg))
	httprouter.Register(engine, service)

	addr := ":" + cfg.HTTP.Port
	log.Info("postgres connection established via pgxpool")
	log.Info("migrations applied", slog.String("dir", "migrations"))
	log.Info("starting api server", slog.String("addr", addr), slog.String("env", cfg.Env))
	if err := engine.Run(addr); err != nil {
		log.Error("server stopped", slog.Any("error", err))
	}
}
