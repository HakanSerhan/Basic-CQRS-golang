package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ecommerce-cqrs/pkg/config"
	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/database"
	"github.com/ecommerce-cqrs/pkg/eventstore"
	"github.com/ecommerce-cqrs/pkg/logger"
	"github.com/ecommerce-cqrs/pkg/messaging"
	"github.com/ecommerce-cqrs/pkg/middleware"

	"github.com/ecommerce-cqrs/services/user-service/internal/application/commands"
	"github.com/ecommerce-cqrs/services/user-service/internal/application/queries"
	"github.com/ecommerce-cqrs/services/user-service/internal/domain"
	"github.com/ecommerce-cqrs/services/user-service/internal/infrastructure/persistence"
	httpInterface "github.com/ecommerce-cqrs/services/user-service/internal/interfaces/http"
)

func main() {
	// Initialize logger
	log := logger.New(logger.Config{
		Level:  "debug",
		Pretty: true,
		Caller: true,
	})

	log.Info().Msg("Starting User Service...")

	// Load configuration
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	cfg.App.Name = "user-service"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize PostgreSQL
	postgresDB, err := database.NewPostgresDB(ctx, cfg.Database, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to PostgreSQL")
	}
	defer postgresDB.Close()

	// Initialize MongoDB
	mongoDB, err := database.NewMongoDB(ctx, cfg.MongoDB, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to MongoDB")
	}
	defer mongoDB.Close(ctx)

	// Initialize RabbitMQ
	rabbitmq, err := messaging.NewRabbitMQ(cfg.RabbitMQ, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to RabbitMQ")
	}
	defer rabbitmq.Close()

	// Initialize Event Registry
	eventRegistry := cqrs.NewEventRegistry()
	domain.RegisterUserEvents(eventRegistry)

	// Initialize Event Store
	eventStore := eventstore.NewPostgresEventStore(postgresDB.Pool(), log, eventRegistry)

	// Initialize Outbox
	outbox := eventstore.NewPostgresOutbox(postgresDB.Pool(), log, 3)

	// Initialize Event Publisher
	eventPublisher := messaging.NewEventPublisher(rabbitmq, log)

	// Start Outbox Processor
	outboxProcessor := eventstore.NewOutboxProcessor(outbox, eventPublisher, log, 100, time.Second)
	go outboxProcessor.Start(ctx)

	// Initialize Repositories
	userRepo := persistence.NewPostgresUserRepository(
		postgresDB.Pool(),
		eventStore,
		outbox,
		eventRegistry,
		log,
	)

	userReadRepo := persistence.NewMongoUserReadRepository(mongoDB, log)

	// Initialize indexes for read repository
	if err := userReadRepo.InitIndexes(ctx); err != nil {
		log.Warn().Err(err).Msg("Failed to initialize MongoDB indexes")
	}

	// Initialize User Projection
	userProjection := domain.NewUserProjection(userReadRepo)

	// Initialize Event Subscriber for projections
	projectionSubscriber := messaging.NewProjectionSubscriber(rabbitmq, log, "user-projections")
	projectionSubscriber.RegisterProjection(userProjection, eventRegistry)
	go func() {
		if err := projectionSubscriber.Start(ctx); err != nil {
			log.Error().Err(err).Msg("Projection subscriber error")
		}
	}()

	// Initialize JWT Auth
	jwtAuth := middleware.NewJWTAuth(middleware.JWTConfig{
		Secret:     cfg.JWT.Secret,
		Issuer:     cfg.JWT.Issuer,
		AccessTTL:  cfg.JWT.AccessTokenTTL,
		RefreshTTL: cfg.JWT.RefreshTokenTTL,
	})

	// Initialize Command Handlers
	registerHandler := commands.NewRegisterUserHandler(userRepo)
	updateHandler := commands.NewUpdateProfileHandler(userRepo)
	changePassHandler := commands.NewChangePasswordHandler(userRepo)
	addAddressHandler := commands.NewAddAddressHandler(userRepo)
	loginHandler := commands.NewLoginHandler(userRepo, jwtAuth)
	refreshHandler := commands.NewRefreshTokenHandler(userRepo, jwtAuth)

	// Initialize Query Handlers
	getUserHandler := queries.NewGetUserByIDHandler(userReadRepo)
	listUsersHandler := queries.NewListUsersHandler(userReadRepo)
	searchUsersHandler := queries.NewSearchUsersHandler(userReadRepo)

	// Initialize HTTP Handlers
	httpHandlers := httpInterface.NewHandlers(
		log,
		registerHandler,
		updateHandler,
		changePassHandler,
		addAddressHandler,
		loginHandler,
		refreshHandler,
		getUserHandler,
		listUsersHandler,
		searchUsersHandler,
	)

	// Initialize Router
	router := httpInterface.NewRouter(httpHandlers, jwtAuth, log)

	// Create HTTP Server
	server := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		log.Info().
			Str("address", cfg.Server.Address()).
			Msg("HTTP server starting")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	// Cancel context to stop background workers
	cancel()

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Server shutdown error")
	}

	log.Info().Msg("Server stopped")
}

func init() {
	// Set default environment if not set
	if os.Getenv("ECOMMERCE_APP_ENVIRONMENT") == "" {
		os.Setenv("ECOMMERCE_APP_ENVIRONMENT", "development")
	}
}


