package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/ecommerce-cqrs/pkg/config"
	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/database"
	"github.com/ecommerce-cqrs/pkg/eventstore"
	"github.com/ecommerce-cqrs/pkg/logger"
	"github.com/ecommerce-cqrs/pkg/messaging"
	"github.com/ecommerce-cqrs/pkg/middleware"

	"github.com/ecommerce-cqrs/services/product-service/internal/domain"
)

func main() {
	log := logger.New(logger.Config{
		Level:  "debug",
		Pretty: true,
		Caller: true,
	})

	log.Info().Msg("Starting Product Service...")

	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}
	cfg.App.Name = "product-service"
	cfg.Server.Port = 8082

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize databases
	postgresDB, err := database.NewPostgresDB(ctx, cfg.Database, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to PostgreSQL")
	}
	defer postgresDB.Close()

	mongoDB, err := database.NewMongoDB(ctx, cfg.MongoDB, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to MongoDB")
	}
	defer mongoDB.Close(ctx)

	rabbitmq, err := messaging.NewRabbitMQ(cfg.RabbitMQ, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to RabbitMQ")
	}
	defer rabbitmq.Close()

	// Initialize Event Registry
	eventRegistry := cqrs.NewEventRegistry()
	domain.RegisterProductEvents(eventRegistry)

	// Initialize Event Store and Outbox
	eventStore := eventstore.NewPostgresEventStore(postgresDB.Pool(), log, eventRegistry)
	outbox := eventstore.NewPostgresOutbox(postgresDB.Pool(), log, 3)
	eventPublisher := messaging.NewEventPublisher(rabbitmq, log)

	// Start Outbox Processor
	outboxProcessor := eventstore.NewOutboxProcessor(outbox, eventPublisher, log, 100, time.Second)
	go outboxProcessor.Start(ctx)

	// Initialize JWT Auth
	jwtAuth := middleware.NewJWTAuth(middleware.JWTConfig{
		Secret:     cfg.JWT.Secret,
		Issuer:     cfg.JWT.Issuer,
		AccessTTL:  cfg.JWT.AccessTokenTTL,
		RefreshTTL: cfg.JWT.RefreshTokenTTL,
	})

	// Create router
	r := chi.NewRouter()
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.RequestLogger(log))
	r.Use(middleware.Recoverer(log))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy","service":"product-service"}`))
	})

	// API routes (simplified for brevity - would have full implementation like user-service)
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/products", listProducts)
		r.Get("/products/{id}", getProduct)
		r.Get("/products/sku/{sku}", getProductBySKU)
		r.Get("/categories", listCategories)
		r.Get("/categories/{id}", getCategory)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(jwtAuth.Authenticate)
			
			// Admin routes
			r.Group(func(r chi.Router) {
				r.Use(jwtAuth.RequireRoles("admin", "seller"))
				r.Post("/products", createProduct)
				r.Put("/products/{id}", updateProduct)
				r.Delete("/products/{id}", deleteProduct)
				r.Post("/categories", createCategory)
			})
		})
	})

	// Suppress unused variable warnings
	_ = eventStore
	_ = outbox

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

	log.Info().Msg("Shutting down server...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Server shutdown error")
	}

	log.Info().Msg("Server stopped")
}

// Handler placeholders
func listProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"items":[],"total_count":0}`))
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"product not found"}}`))
}

func getProductBySKU(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"product not found"}}`))
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"success":true}`))
}

func updateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"success":true}`))
}

func deleteProduct(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func listCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"items":[]}`))
}

func getCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"category not found"}}`))
}

func createCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"success":true}`))
}


