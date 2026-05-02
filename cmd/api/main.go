// REST API for go-hexa (hexagonal layout).
//
// @title                       go-hexa API
// @version                     1.0
// @description                 REST API with Gin, PostgreSQL, and Redis. Interactive docs live at /swagger/index.html.
// @BasePath                    /
//
// @schemes                     http https
// @host                        localhost:8080
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-hexa/config"
	rediscache "go-hexa/internal/adapters/cache/redis"
	"go-hexa/internal/adapters/db/postgres"
	httpadapter "go-hexa/internal/adapters/http"
	"go-hexa/internal/adapters/http/handler"
	"go-hexa/internal/adapters/http/routes"
	"go-hexa/internal/application/user"
	"go-hexa/pkg/logger"

	"github.com/joho/godotenv"

	_ "go-hexa/docs" // Swagger UI + generated OpenAPI (see Makefile `swagger-gen`).
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}
	log := logger.New("[" + cfg.AppName + "]")

	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, cfg.Postgres)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	redisClient, err := rediscache.New(cfg.Redis)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer redisClient.Close()

	userRepo := postgres.NewUserRepository(pool)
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

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
