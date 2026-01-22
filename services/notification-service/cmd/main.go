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
	log.Info().Msg("Starting Notification Service...")

	cfg, _ := config.Load("")
	cfg.App.Name = "notification-service"
	cfg.Server.Port = 8088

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
		w.Write([]byte(`{"status":"healthy","service":"notification-service"}`))
	})

	r.Route("/api/v1/notifications", func(r chi.Router) {
		r.Use(jwtAuth.Authenticate)
		r.Get("/", listNotifications)
		r.Get("/{id}", getNotification)
		r.Get("/unread", getUnreadNotifications)
		r.Post("/{id}/read", markAsRead)
		r.Post("/read-all", markAllAsRead)
		
		// Admin/Internal endpoints
		r.Group(func(r chi.Router) {
			r.Use(jwtAuth.RequireRoles("admin"))
			r.Post("/send", sendNotification)
			r.Post("/send-bulk", sendBulkNotification)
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

func listNotifications(w http.ResponseWriter, r *http.Request)     { w.Write([]byte(`{"items":[],"total_count":0}`)) }
func getNotification(w http.ResponseWriter, r *http.Request)       { w.WriteHeader(404) }
func getUnreadNotifications(w http.ResponseWriter, r *http.Request){ w.Write([]byte(`{"items":[],"count":0}`)) }
func markAsRead(w http.ResponseWriter, r *http.Request)            { w.Write([]byte(`{"success":true}`)) }
func markAllAsRead(w http.ResponseWriter, r *http.Request)         { w.Write([]byte(`{"success":true}`)) }
func sendNotification(w http.ResponseWriter, r *http.Request)      { w.WriteHeader(201); w.Write([]byte(`{"notification_id":""}`)) }
func sendBulkNotification(w http.ResponseWriter, r *http.Request)  { w.WriteHeader(201); w.Write([]byte(`{"count":0}`)) }


