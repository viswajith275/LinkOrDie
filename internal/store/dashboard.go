package store

import (
	"context"
	"link_or_die/internal/domains/dashboard"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DashboardRepository struct {
	db *pgxpool.Pool
}

func CreateDashboardRepo(db *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{
		db: db,
	}
}

func (r *DashboardRepository) Stats(ctx context.Context, userID uuid.UUID) (*dashboard.Stats, error) {
	var stats dashboard.Stats
	var total, alive, flaky, dead, pending, collections, inCollections, uncollected int64

	err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE state = 'alive'),
			COUNT(*) FILTER (WHERE state = 'flaky'),
			COUNT(*) FILTER (WHERE state = 'dead'),
			COUNT(*) FILTER (WHERE state = 'pending'),
			(SELECT COUNT(*) FROM collections WHERE user_id = $1),
			COUNT(*) FILTER (WHERE collection_id IS NOT NULL),
			COUNT(*) FILTER (WHERE collection_id IS NULL)
		FROM links
		WHERE user_id = $1
	`, userID).Scan(&total, &alive, &flaky, &dead, &pending, &collections, &inCollections, &uncollected)
	if err != nil {
		return nil, translatePgError(err, "loading dashboard stats")
	}

	stats.Total = int(total)
	stats.Alive = int(alive)
	stats.Flaky = int(flaky)
	stats.Dead = int(dead)
	stats.Pending = int(pending)
	stats.Collections = int(collections)
	stats.InCollections = int(inCollections)
	stats.Uncollected = int(uncollected)

	return &stats, nil
}
