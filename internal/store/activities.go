package store

import (
	"context"
	"link_or_die/internal/domains/links"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PendingTransitionEmail struct {
	ID         int64
	LinkID     uuid.UUID
	Recipient  string
	Title      string
	URL        string
	FromState  string
	ToState    string
	Outcome    string
	Cause      *string
	OccurredAt time.Time
	StatusCode *int32
	Details    *string
}

// repo for checks, transitions
type ActivityRepository struct {
	db *pgxpool.Pool
}

func CreateActivityRepo(db *pgxpool.Pool) *ActivityRepository {
	return &ActivityRepository{
		db: db,
	}
}

func (r *ActivityRepository) ListChecks(ctx context.Context, userID uuid.UUID, limit int) ([]links.Check, error) {
	return r.listChecks(ctx, userID, nil, limit)
}

func (r *ActivityRepository) ListChecksByLink(ctx context.Context, userID, linkID uuid.UUID, limit int) ([]links.Check, error) {
	return r.listChecks(ctx, userID, &linkID, limit)
}

func (r *ActivityRepository) listChecks(ctx context.Context, userID uuid.UUID, linkID *uuid.UUID, limit int) ([]links.Check, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ch.id, ch.link_id, ch.checked_at, ch.outcome, ch.status_code, ch.final_url,
		       ch.method, ch.elapsed_ms, ch.error
		FROM checks ch
		JOIN links l ON l.id = ch.link_id
		WHERE l.user_id = $1 AND ($3::uuid IS NULL OR ch.link_id = $3)
		ORDER BY ch.checked_at DESC
		LIMIT $2
	`, userID, limit, linkID)
	if err != nil {
		return nil, translatePgError(err, "listing checks")
	}
	defer rows.Close()

	var out []links.Check
	for rows.Next() {
		var check links.Check
		if err := rows.Scan(&check.ID, &check.LinkID, &check.CheckedAt, &check.Outcome,
			&check.StatusCode, &check.FinalURL, &check.Method, &check.ElapsedMS, &check.Error); err != nil {
			return nil, err
		}
		out = append(out, check)
	}

	return out, rows.Err()
}

func (r *ActivityRepository) ListTransitions(ctx context.Context, userID uuid.UUID, limit int) ([]links.Transition, error) {
	return r.listTransitions(ctx, userID, nil, limit)
}

func (r *ActivityRepository) ListTransitionsByLink(ctx context.Context, userID, linkID uuid.UUID, limit int) ([]links.Transition, error) {
	return r.listTransitions(ctx, userID, &linkID, limit)
}

func (r *ActivityRepository) listTransitions(ctx context.Context, userID uuid.UUID, linkID *uuid.UUID, limit int) ([]links.Transition, error) {
	rows, err := r.db.Query(ctx, `
		SELECT t.id, t.link_id, COALESCE(NULLIF(l.title, ''), l.host),
		       t.from_state, t.to_state, t.outcome, t.cause,
		       t.occurred_at, t.acknowledged_at
		FROM transitions t
		JOIN links l ON l.id = t.link_id
		WHERE l.user_id = $1 AND ($3::uuid IS NULL OR t.link_id = $3)
		ORDER BY t.occurred_at DESC
		LIMIT $2
	`, userID, limit, linkID)
	if err != nil {
		return nil, translatePgError(err, "listing transitions")
	}
	defer rows.Close()

	var out []links.Transition
	for rows.Next() {
		var transition links.Transition
		if err := rows.Scan(&transition.ID, &transition.LinkID, &transition.LinkTitle,
			&transition.FromState, &transition.ToState, &transition.Outcome, &transition.Cause,
			&transition.OccurredAt, &transition.AcknowledgedAt); err != nil {
			return nil, err
		}
		out = append(out, transition)
	}

	return out, rows.Err()
}

func (r *ActivityRepository) NextUnacknowledgedTransition(ctx context.Context, tx pgx.Tx, skipped []int64) (*PendingTransitionEmail, error) {
	var pending PendingTransitionEmail
	err := tx.QueryRow(ctx, `
		SELECT t.id, t.link_id, COALESCE(u.email, ''), COALESCE(NULLIF(l.title, ''), l.host), l.url,
		       t.from_state::text, t.to_state::text, COALESCE(t.outcome::text, ''), t.cause::text,
		       t.occurred_at, ch.status_code, ch.error
		FROM transitions t
		JOIN links l ON l.id = t.link_id
		JOIN users u ON u.id = l.user_id
		LEFT JOIN LATERAL (
			SELECT status_code, error
			FROM checks
			WHERE link_id = t.link_id AND checked_at = t.occurred_at
			ORDER BY id DESC
			LIMIT 1
		) ch ON true
		WHERE t.acknowledged_at IS NULL
		  AND t.id <> ALL(COALESCE($1::bigint[], ARRAY[]::bigint[]))
		ORDER BY t.occurred_at, t.id
		LIMIT 1
		FOR UPDATE OF t SKIP LOCKED
	`, skipped).Scan(&pending.ID, &pending.LinkID, &pending.Recipient, &pending.Title, &pending.URL,
		&pending.FromState, &pending.ToState, &pending.Outcome, &pending.Cause,
		&pending.OccurredAt, &pending.StatusCode, &pending.Details)
	if err != nil {
		return nil, err
	}
	return &pending, nil
}

func (r *ActivityRepository) AcknowledgeTransition(ctx context.Context, tx pgx.Tx, id int64) error {
	_, err := tx.Exec(ctx, `UPDATE transitions SET acknowledged_at = now() WHERE id = $1`, id)
	if err != nil {
		return translatePgError(err, "acknowledging transition email")
	}
	return nil
}
