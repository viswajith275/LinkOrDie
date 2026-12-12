package store

import (
	"context"
	"link_or_die/internal/domains/links"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
