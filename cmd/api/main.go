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
	bootstrap "go-hexa/internal/bootstrap"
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
	rt, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		log.Fatalf("bootstrap: %v", err)
	}
	defer func() {
		if err := rt.Close(); err != nil {
			log.Printf("close resources: %v", err)
		}
	}()

	go func() {
		log.Printf("listening on %s", rt.Server.Addr)
		if err := rt.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := rt.Server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
