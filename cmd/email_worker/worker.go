package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"link_or_die/internal/config"
	"link_or_die/internal/email"
	"link_or_die/internal/store"
	"link_or_die/internal/worker"
)

func run() error {
	cfg := config.LoadConfig()
	mailer, err := email.NewConfiguredClient(
		cfg.ResendAPIKey, cfg.ResendFrom,
		cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom,
	)
	if err != nil {
		return err
	}
	if mailer == nil {
		return fmt.Errorf("RESEND_API_KEY or SMTP_HOST must be set for the email worker")
	}
	db, err := store.ConnectDatabase(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	w := worker.NewEmailWorker(db, store.CreateActivityRepo(db), mailer, cfg, slog.Default())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := w.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("email worker stopped", "err", err)
		os.Exit(1)
	}
}
