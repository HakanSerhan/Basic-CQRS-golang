package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/ecommerce-cqrs/pkg/config"
	"github.com/ecommerce-cqrs/pkg/logger"
	"github.com/ecommerce-cqrs/pkg/middleware"
)

func main() {
	log := logger.New(logger.Config{Level: "debug", Pretty: true, Caller: true})
	log.Info().Msg("Starting Inventory Service...")

	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}
	cfg.App.Name = "inventory-service"
	cfg.Server.Port = 8083

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jwtAuth := middleware.NewJWTAuth(middleware.JWTConfig{
		Secret:     cfg.JWT.Secret,
		Issuer:     cfg.JWT.Issuer,
		AccessTTL:  cfg.JWT.AccessTokenTTL,
		RefreshTTL: cfg.JWT.RefreshTokenTTL,
	})

	r := chi.NewRouter()
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.RequestLogger(log))
	r.Use(middleware.Recoverer(log))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy","service":"inventory-service"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/inventory/{productId}", getStockLevel)
		r.Get("/inventory/low-stock", getLowStockItems)

		r.Group(func(r chi.Router) {
			r.Use(jwtAuth.Authenticate)
			r.Post("/inventory", createInventoryItem)
			r.Post("/inventory/{productId}/add", addStock)
			r.Post("/inventory/{productId}/remove", removeStock)
			r.Post("/inventory/{productId}/reserve", reserveStock)
			r.Post("/inventory/reservations/{id}/release", releaseReservation)
			r.Post("/inventory/reservations/{id}/confirm", confirmReservation)
		})
	})

	server := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		log.Info().Str("address", cfg.Server.Address()).Msg("HTTP server starting")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	cancel()
	server.Shutdown(ctx)
	log.Info().Msg("Server stopped")
}

func getStockLevel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"product_id":"","quantity":0,"available":0}`))
}

func getLowStockItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"items":[]}`))
}

func createInventoryItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"success":true}`))
}

func addStock(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"success":true}`))
}

func removeStock(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"success":true}`))
}

func reserveStock(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"reservation_id":"","expires_at":""}`))
}

func releaseReservation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"success":true}`))
}

func confirmReservation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"success":true}`))
}


