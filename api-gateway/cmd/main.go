package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"

	"github.com/ecommerce-cqrs/pkg/config"
	"github.com/ecommerce-cqrs/pkg/logger"
	"github.com/ecommerce-cqrs/pkg/middleware"
)

// ServiceConfig holds configuration for a backend service
type ServiceConfig struct {
	Name    string
	URL     string
	Prefix  string
}

var services = []ServiceConfig{
	{Name: "user-service", URL: "http://user-service:8081", Prefix: "/api/v1/users"},
	{Name: "user-service", URL: "http://user-service:8081", Prefix: "/api/v1/auth"},
	{Name: "product-service", URL: "http://product-service:8082", Prefix: "/api/v1/products"},
	{Name: "product-service", URL: "http://product-service:8082", Prefix: "/api/v1/categories"},
	{Name: "inventory-service", URL: "http://inventory-service:8083", Prefix: "/api/v1/inventory"},
	{Name: "cart-service", URL: "http://cart-service:8084", Prefix: "/api/v1/cart"},
	{Name: "order-service", URL: "http://order-service:8085", Prefix: "/api/v1/orders"},
	{Name: "payment-service", URL: "http://payment-service:8086", Prefix: "/api/v1/payments"},
	{Name: "shipping-service", URL: "http://shipping-service:8087", Prefix: "/api/v1/shipments"},
	{Name: "notification-service", URL: "http://notification-service:8088", Prefix: "/api/v1/notifications"},
}

func main() {
	log := logger.New(logger.Config{Level: "debug", Pretty: true, Caller: true})
	log.Info().Msg("Starting API Gateway...")

	cfg, _ := config.Load("")
	cfg.App.Name = "api-gateway"
	cfg.Server.Port = 8080

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize JWT Auth for token validation
	jwtAuth := middleware.NewJWTAuth(middleware.JWTConfig{
		Secret:     cfg.JWT.Secret,
		Issuer:     cfg.JWT.Issuer,
		AccessTTL:  cfg.JWT.AccessTokenTTL,
		RefreshTTL: cfg.JWT.RefreshTokenTTL,
	})

	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.RequestLogger(log))
	r.Use(middleware.Recoverer(log))
	r.Use(middleware.CORS(
		[]string{"*"},
		[]string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		[]string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
	))

	// Rate limiting - 100 requests per minute per IP
	r.Use(httprate.LimitByIP(100, time.Minute))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy","service":"api-gateway"}`))
	})

	// API documentation endpoint
	r.Get("/api", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"name": "E-Commerce CQRS API",
			"version": "1.0.0",
			"services": [
				{"name": "users", "prefix": "/api/v1/users"},
				{"name": "auth", "prefix": "/api/v1/auth"},
				{"name": "products", "prefix": "/api/v1/products"},
				{"name": "categories", "prefix": "/api/v1/categories"},
				{"name": "inventory", "prefix": "/api/v1/inventory"},
				{"name": "cart", "prefix": "/api/v1/cart"},
				{"name": "orders", "prefix": "/api/v1/orders"},
				{"name": "payments", "prefix": "/api/v1/payments"},
				{"name": "shipments", "prefix": "/api/v1/shipments"},
				{"name": "notifications", "prefix": "/api/v1/notifications"}
			]
		}`))
	})

	// Proxy routes to backend services
	for _, svc := range services {
		targetURL, err := url.Parse(svc.URL)
		if err != nil {
			log.Error().Err(err).Str("service", svc.Name).Msg("Failed to parse service URL")
			continue
		}

		proxy := httputil.NewSingleHostReverseProxy(targetURL)
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			log.Error().Err(err).Str("service", svc.Name).Msg("Proxy error")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			w.Write([]byte(`{"error":{"code":"SERVICE_UNAVAILABLE","message":"service temporarily unavailable"}}`))
		}

		prefix := svc.Prefix
		r.Route(prefix, func(r chi.Router) {
			r.HandleFunc("/*", func(w http.ResponseWriter, r *http.Request) {
				proxy.ServeHTTP(w, r)
			})
			r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				proxy.ServeHTTP(w, r)
			})
		})

		log.Info().
			Str("service", svc.Name).
			Str("prefix", prefix).
			Str("target", svc.URL).
			Msg("Registered service route")
	}

	// Aggregate health check for all services
	r.Get("/health/services", func(w http.ResponseWriter, r *http.Request) {
		results := make(map[string]string)
		client := &http.Client{Timeout: 2 * time.Second}

		for _, svc := range services {
			resp, err := client.Get(svc.URL + "/health")
			if err != nil {
				results[svc.Name] = "unhealthy"
				continue
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				results[svc.Name] = "healthy"
			} else {
				results[svc.Name] = "unhealthy"
			}
		}

		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"services":{`)
		first := true
		for name, status := range results {
			if !first {
				io.WriteString(w, ",")
			}
			io.WriteString(w, `"`+name+`":"`+status+`"`)
			first = false
		}
		io.WriteString(w, `}}`)
	})

	_ = jwtAuth // Will be used for more advanced auth scenarios

	server := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		log.Info().Str("address", cfg.Server.Address()).Msg("API Gateway starting")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down API Gateway...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Shutdown error")
	}

	log.Info().Msg("API Gateway stopped")
}


