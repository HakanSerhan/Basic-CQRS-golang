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
	log.Info().Msg("Starting Payment Service...")

	cfg, _ := config.Load("")
	cfg.App.Name = "payment-service"
	cfg.Server.Port = 8086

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
		w.Write([]byte(`{"status":"healthy","service":"payment-service"}`))
	})

	r.Route("/api/v1/payments", func(r chi.Router) {
		r.Use(jwtAuth.Authenticate)
		r.Post("/", createPayment)
		r.Get("/{id}", getPayment)
		r.Get("/order/{orderId}", getPaymentByOrder)
		r.Post("/{id}/process", processPayment)
		r.Post("/{id}/refund", refundPayment)
		
		// Webhook for payment gateway callbacks
		r.Post("/webhook", handleWebhook)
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

func createPayment(w http.ResponseWriter, r *http.Request)    { w.WriteHeader(201); w.Write([]byte(`{"payment_id":""}`)) }
func getPayment(w http.ResponseWriter, r *http.Request)       { w.WriteHeader(404) }
func getPaymentByOrder(w http.ResponseWriter, r *http.Request){ w.WriteHeader(404) }
func processPayment(w http.ResponseWriter, r *http.Request)   { w.Write([]byte(`{"success":true}`)) }
func refundPayment(w http.ResponseWriter, r *http.Request)    { w.Write([]byte(`{"success":true}`)) }
func handleWebhook(w http.ResponseWriter, r *http.Request)    { w.WriteHeader(200) }


