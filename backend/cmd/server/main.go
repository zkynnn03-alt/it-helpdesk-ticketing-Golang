package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"it-helpdesk-ticketing-golang/backend/internal/auth"
	"it-helpdesk-ticketing-golang/backend/internal/broadcast"
	deliveryhttp "it-helpdesk-ticketing-golang/backend/internal/delivery/http"
	"it-helpdesk-ticketing-golang/backend/internal/repository"
	"it-helpdesk-ticketing-golang/backend/pkg/config"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Error("load .env file", "error", err)
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	eventPublisher, err := broadcast.NewPublisher(cfg.Broadcast, logger)
	if err != nil {
		logger.Error("initialize broadcast publisher", "error", err)
		os.Exit(1)
	}

	db, err := repository.NewMySQLConnection(cfg.Database)
	if err != nil {
		logger.Error("connect to MySQL database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("close MySQL database connection", "error", err)
		}
	}()

	sessions, err := auth.NewFileStore(cfg.SessionDirectory, cfg.SessionLifetime)
	if err != nil {
		logger.Error("initialize authentication sessions", "error", err)
		os.Exit(1)
	}
	proofStorage, err := deliveryhttp.NewLocalProofStorage(cfg.TicketProofDirectory, cfg.TicketProofMaxBytes)
	if err != nil {
		logger.Error("initialize ticket proof storage", "error", err)
		os.Exit(1)
	}

	if cfg.APIKey == "" {
		logger.Warn("GO_BACKEND_API_KEY is empty; internal admin endpoints will return 503")
	}

	server := &http.Server{
		Addr: cfg.Address,
		Handler: deliveryhttp.NewRouterWithAuthProofEventPublisherAndPasswordResetMailer(
			repository.NewTicketRepositoryWithLockMinutes(db, cfg.TicketLockMinutes),
			cfg.APIKey,
			repository.NewAuthenticationRepository(db),
			sessions,
			proofStorage,
			deliveryhttp.AuthConfig{
				CookieSecure:               cfg.SessionCookieSecure,
				SessionLifetime:            cfg.SessionLifetime,
				RememberSessionLifetime:    cfg.RememberSessionLifetime,
				PasswordMinimumLength:      cfg.PasswordMinimumLength,
				RequireComplexPassword:     cfg.RequireComplexPassword,
				CheckUncompromisedPassword: cfg.CheckUncompromisedPassword,
				PasswordResetURL:           cfg.Mail.AppURL,
			},
			eventPublisher,
			deliveryhttp.NewSMTPPasswordResetMailer(deliveryhttp.SMTPPasswordResetMailConfig{
				Host:        cfg.Mail.Host,
				Port:        cfg.Mail.Port,
				Username:    cfg.Mail.Username,
				Password:    cfg.Mail.Password,
				Encryption:  cfg.Mail.Encryption,
				FromAddress: cfg.Mail.FromAddress,
				FromName:    cfg.Mail.FromName,
				Timeout:     cfg.Mail.Timeout,
			}),
		),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("Go backend listening", "address", cfg.Address)
		serverErrors <- server.ListenAndServe()
	}()

	shutdownContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-shutdownContext.Done():
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
			if closeErr := server.Close(); closeErr != nil {
				logger.Error("force close failed", "error", closeErr)
			}
			os.Exit(1)
		}

		if err := <-serverErrors; !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}

}
