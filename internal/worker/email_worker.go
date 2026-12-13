package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"link_or_die/internal/config"
	"link_or_die/internal/email"
	"link_or_die/internal/store"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EmailWorker struct {
	pool   *pgxpool.Pool
	repo   *store.ActivityRepository
	mailer *email.Client
	cfg    *config.Config
	log    *slog.Logger
}

func NewEmailWorker(pool *pgxpool.Pool, repo *store.ActivityRepository, mailer *email.Client, cfg *config.Config, logger *slog.Logger) *EmailWorker {
	if logger == nil {
		logger = slog.Default()
	}
	return &EmailWorker{pool: pool, repo: repo, mailer: mailer, cfg: cfg, log: logger}
}

func (w *EmailWorker) Run(ctx context.Context) error {
	w.log.Info("email worker started", "interval", w.cfg.Interval, "batch_size", w.cfg.BatchSize)
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			w.log.Info("email worker stopping", "reason", ctx.Err())
			return ctx.Err()
		case <-timer.C:
			if err := w.tick(ctx); err != nil && !errors.Is(err, context.Canceled) {
				w.log.Error("email worker tick failed", "err", err)
			}
			timer.Reset(w.cfg.Interval)
		}
	}
}

func (w *EmailWorker) tick(ctx context.Context) error {
	started := time.Now()
	var failed []int64
	var processedCount int
	for i := 0; i < w.cfg.BatchSize; i++ {
		failedID, processed, err := w.processOne(ctx, failed)
		if err != nil {
			return err
		}
		if !processed {
			break
		}
		processedCount++
		if failedID != 0 {
			failed = append(failed, failedID)
		}
	}
	if processedCount == 0 {
		w.log.Info("email worker poll found no pending transitions", "duration", time.Since(started))
	} else {
		w.log.Info("email worker poll complete", "processed", processedCount, "send_failures", len(failed), "duration", time.Since(started))
	}
	return nil
}

func (w *EmailWorker) processOne(ctx context.Context, skipped []int64) (int64, bool, error) {
	tx, err := w.pool.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	pending, err := w.repo.NextUnacknowledgedTransition(ctx, tx, skipped)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	w.log.Info("email worker picked transition", "transition_id", pending.ID, "from_state", pending.FromState, "to_state", pending.ToState)
	if pending.FromState != "pending" || pending.ToState != "alive" {
		if pending.Recipient != "" {
			change := email.StateChange{
				Title:     pending.Title,
				URL:       pending.URL,
				FromState: pending.FromState,
				ToState:   pending.ToState,
				Outcome:   pending.Outcome,
				Cause:     stringValue(pending.Cause),
				Details:   stringValue(pending.Details),
				CheckedAt: pending.OccurredAt,
			}
			if pending.StatusCode != nil {
				change.StatusCode = fmt.Sprint(*pending.StatusCode)
			}
			// Keep this row locked until acknowledgement so parallel email workers cannot send it twice.
			if err := w.mailer.SendStateChange(pending.Recipient, change); err != nil {
				w.log.Error("transition email send failed", "transition_id", pending.ID, "err", err)
				return pending.ID, true, nil
			}
			w.log.Info("transition email sent", "transition_id", pending.ID, "from_state", pending.FromState, "to_state", pending.ToState)
		}
	}
	if err := w.repo.AcknowledgeTransition(ctx, tx, pending.ID); err != nil {
		return 0, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, false, err
	}
	if pending.FromState == "pending" && pending.ToState == "alive" {
		w.log.Debug("transition acknowledged without email", "transition_id", pending.ID, "reason", "initial_pending_to_alive")
	} else if pending.Recipient == "" {
		w.log.Warn("transition acknowledged without email", "transition_id", pending.ID, "reason", "missing_recipient")
	}
	return 0, true, nil
}

// convert pointer to value
func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
