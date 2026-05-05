package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go-hexa/config"
	rediscache "go-hexa/internal/adapters/cache/redis"
	"go-hexa/internal/adapters/db/postgres"
	httpadapter "go-hexa/internal/adapters/http"
	"go-hexa/internal/adapters/http/handler"
	"go-hexa/internal/adapters/http/routes"
	"go-hexa/internal/application/user"
)

// Runtime holds the fully wired HTTP server and shutdown resources.
type Runtime struct {
	Server *http.Server
	close  func() error
}

// Build wires adapters + use cases and returns an HTTP runtime.
func Build(ctx context.Context, cfg *config.Config) (*Runtime, error) {
	db, err := postgres.NewDB(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("postgres sql db: %w", err)
	}

	redisClient, err := rediscache.New(cfg.Redis)
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("redis: %w", err)
	}

	userRepo := postgres.NewUserRepository(db)
	userUsecase := user.NewUserUsecase(userRepo, redisClient)
	userH := handler.NewUserHandler(userUsecase)

	srv := &http.Server{
		Addr: ":" + cfg.HTTPPort,
		Handler: httpadapter.NewRouter(routes.HTTPHandlers{
			User: userH,
		}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return &Runtime{
		Server: srv,
		close: func() error {
			if err := redisClient.Close(); err != nil {
				_ = sqlDB.Close()
				return err
			}
			return sqlDB.Close()
		},
	}, nil
}

// Close releases runtime resources (DB, Redis, ...).
func (r *Runtime) Close() error {
	if r == nil || r.close == nil {
		return nil
	}
	return r.close()
}
