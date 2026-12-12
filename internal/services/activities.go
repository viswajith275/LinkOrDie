package services

import (
	"context"
	"link_or_die/internal/domains/links"
	"link_or_die/internal/store"

	"github.com/google/uuid"
)

const (
	defaultActivityLimit = 25
	maxActivityLimit     = 100
)

type ActivityService struct {
	r *store.ActivityRepository
}

func CreateActivityService(r *store.ActivityRepository) *ActivityService {
	return &ActivityService{
		r: r,
	}
}

func (s *ActivityService) ListChecks(c context.Context, userID uuid.UUID, limit int) ([]links.Check, error) {
	return s.r.ListChecks(c, userID, normalizeLimit(limit))
}

func (s *ActivityService) ListChecksByLink(c context.Context, userID, linkID uuid.UUID, limit int) ([]links.Check, error) {
	return s.r.ListChecksByLink(c, userID, linkID, normalizeLimit(limit))
}

func (s *ActivityService) ListTransitions(c context.Context, userID uuid.UUID, limit int) ([]links.Transition, error) {
	return s.r.ListTransitions(c, userID, normalizeLimit(limit))
}

func (s *ActivityService) ListTransitionsByLink(c context.Context, userID, linkID uuid.UUID, limit int) ([]links.Transition, error) {
	return s.r.ListTransitionsByLink(c, userID, linkID, normalizeLimit(limit))
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultActivityLimit
	}
	if limit > maxActivityLimit {
		return maxActivityLimit
	}
	return limit
}
