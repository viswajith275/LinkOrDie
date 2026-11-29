package services

import (
	"context"
	"link_or_die/internal/domains/dashboard"
	"link_or_die/internal/store"

	"github.com/google/uuid"
)

type DashboardService struct {
	r *store.DashboardRepository
}

func CreateDashboardService(r *store.DashboardRepository) *DashboardService {
	return &DashboardService{
		r: r,
	}
}

func (s *DashboardService) Stats(c context.Context, userID uuid.UUID) (*dashboard.Stats, error) {
	return s.r.Stats(c, userID)
}
