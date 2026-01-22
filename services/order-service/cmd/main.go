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
	log.Info().Msg("Starting Order Service...")

	cfg, _ := config.Load("")
	cfg.App.Name = "order-service"
	cfg.Server.Port = 8085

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
		w.Write([]byte(`{"status":"healthy","service":"order-service"}`))
	})

	r.Route("/api/v1/orders", func(r chi.Router) {
		r.Use(jwtAuth.Authenticate)
		r.Post("/", createOrder)
		r.Get("/", listOrders)
		r.Get("/{id}", getOrder)
		r.Get("/number/{orderNumber}", getOrderByNumber)
		r.Post("/{id}/cancel", cancelOrder)
		
		r.Group(func(r chi.Router) {
			r.Use(jwtAuth.RequireRoles("admin"))
			r.Put("/{id}/status", updateOrderStatus)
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

func createOrder(w http.ResponseWriter, r *http.Request)       { w.WriteHeader(201); w.Write([]byte(`{"order_id":"","order_number":""}`)) }
func listOrders(w http.ResponseWriter, r *http.Request)        { w.Write([]byte(`{"items":[],"total_count":0}`)) }
func getOrder(w http.ResponseWriter, r *http.Request)          { w.WriteHeader(404) }
func getOrderByNumber(w http.ResponseWriter, r *http.Request)  { w.WriteHeader(404) }
func cancelOrder(w http.ResponseWriter, r *http.Request)       { w.Write([]byte(`{"success":true}`)) }
func updateOrderStatus(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"success":true}`)) }


