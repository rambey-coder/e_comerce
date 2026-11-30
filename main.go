package main

import (
	"context"
	"e_comerce/internal/database"
	"e_comerce/internal/handler"
	"e_comerce/internal/middleware"
	"e_comerce/internal/repository"
	"e_comerce/internal/router"
	"e_comerce/internal/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("error loading .env")
	}
	ctx := context.Background()

	pool, err := database.NewPool(ctx)
	if err != nil {
		log.Fatal("error connecting to database:", err)
	}

	defer pool.Close()

	repo := repository.New(pool)
	authService := service.NewAuthService(repo)
	orderService := service.NewOrderService(repo)
	productService := service.NewProductService(repo)

	h := handler.NewHandler(repo, authService, orderService, productService)

	r := router.NewRouter(h)
	mux := r.SetupRoutes()

	timeoutMW := middleware.Timeout(5 * time.Second)

	finalHandler := middleware.Recover(
		middleware.RequestID(
			middleware.Logging(
				timeoutMW(mux),
			),
		),
	)

	srv := &http.Server{
		Addr:         ":8082",
		Handler:      finalHandler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	_, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer cancel()

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("server error", err)
	}

}
