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
	log.Info().Msg("Starting Cart Service...")

	cfg, _ := config.Load("")
	cfg.App.Name = "cart-service"
	cfg.Server.Port = 8084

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
		w.Write([]byte(`{"status":"healthy","service":"cart-service"}`))
	})

	r.Route("/api/v1/cart", func(r chi.Router) {
		r.Use(jwtAuth.OptionalAuth)
		r.Get("/", getCart)
		r.Post("/items", addToCart)
		r.Put("/items/{itemId}", updateCartItem)
		r.Delete("/items/{itemId}", removeFromCart)
		r.Delete("/", clearCart)
		r.Post("/coupon", applyCoupon)
		r.Delete("/coupon", removeCoupon)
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

func getCart(w http.ResponseWriter, r *http.Request)        { w.Write([]byte(`{"items":[],"total":"0"}`)) }
func addToCart(w http.ResponseWriter, r *http.Request)      { w.WriteHeader(201); w.Write([]byte(`{"success":true}`)) }
func updateCartItem(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"success":true}`)) }
func removeFromCart(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"success":true}`)) }
func clearCart(w http.ResponseWriter, r *http.Request)      { w.Write([]byte(`{"success":true}`)) }
func applyCoupon(w http.ResponseWriter, r *http.Request)    { w.Write([]byte(`{"success":true}`)) }
func removeCoupon(w http.ResponseWriter, r *http.Request)   { w.Write([]byte(`{"success":true}`)) }


