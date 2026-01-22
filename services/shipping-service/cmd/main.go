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
	log.Info().Msg("Starting Shipping Service...")

	cfg, _ := config.Load("")
	cfg.App.Name = "shipping-service"
	cfg.Server.Port = 8087

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jwtAuth := middleware.NewJWTAuth(middleware.JWTConfig{
		Secret: cfg.JWT.Secret, Issuer: cfg.JWT.Issuer,
		AccessTTL: cfg.JWT.AccessTokenTTL, RefreshTTL: cfg.JWT.RefreshTokenTTL,
	})

	r := chi.NewRouter()
	r.Use(chiMiddleware.RequestID, chiMiddleware.RealIP)
	r.Use(middleware.RequestLogger(log), middleware.Recoverer(log))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"healthy","service":"shipping-service"}`))
	})

	r.Route("/api/v1/shipments", func(r chi.Router) {
		// Public tracking
		r.Get("/track/{trackingNumber}", trackShipment)
		
		r.Group(func(r chi.Router) {
			r.Use(jwtAuth.Authenticate)
			r.Post("/", createShipment)
			r.Get("/{id}", getShipment)
			r.Get("/order/{orderId}", getShipmentByOrder)
			r.Put("/{id}/status", updateShipmentStatus)
			r.Post("/{id}/delivered", markDelivered)
		})
	})

	server := &http.Server{Addr: cfg.Server.Address(), Handler: r}

	go func() {
		log.Info().Str("address", cfg.Server.Address()).Msg("HTTP server starting")
		server.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()
	server.Shutdown(ctx)
}

func createShipment(w http.ResponseWriter, r *http.Request)       { w.WriteHeader(201); w.Write([]byte(`{"shipment_id":"","tracking_number":""}`)) }
func getShipment(w http.ResponseWriter, r *http.Request)          { w.WriteHeader(404) }
func getShipmentByOrder(w http.ResponseWriter, r *http.Request)   { w.WriteHeader(404) }
func trackShipment(w http.ResponseWriter, r *http.Request)        { w.WriteHeader(404) }
func updateShipmentStatus(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"success":true}`)) }
func markDelivered(w http.ResponseWriter, r *http.Request)        { w.Write([]byte(`{"success":true}`)) }


