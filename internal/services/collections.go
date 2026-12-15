package services

import (
	"context"
	"link_or_die/internal/apperror"
	"link_or_die/internal/domains/collections"
	"link_or_die/internal/store"
	"strings"

	"github.com/google/uuid"
)

type CollectionService struct {
	r *store.CollectionRepository
}

func CreateCollectionService(r *store.CollectionRepository) *CollectionService {
	return &CollectionService{
		r: r,
	}
}

func (s *CollectionService) CreateCollection(c context.Context, userID uuid.UUID, req collections.CreateCollectionRequest) (*collections.Collection, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, apperror.NewValidation("name", "Collection name is required")
	}
	return s.r.Create(c, userID, name)
}

func (s *CollectionService) List(c context.Context, userID uuid.UUID) ([]collections.Collection, error) {
	return s.r.FindAllCollectionOfUser(c, userID)
}

func (s *CollectionService) ListSummaries(c context.Context, userID uuid.UUID) ([]collections.Summary, error) {
	return s.r.ListSummaries(c, userID)
}

func (s *CollectionService) ListSummariesPage(c context.Context, userID uuid.UUID, limit, offset int) ([]collections.Summary, error) {
	return s.r.ListSummariesPage(c, userID, limit, offset)
}

func (s *CollectionService) Get(c context.Context, userID, id uuid.UUID) (*collections.Collection, error) {
	return s.r.FindCollectionByID(c, userID, id)
}

func (s *CollectionService) Update(c context.Context, userID, id uuid.UUID, req collections.CreateCollectionRequest) (*collections.Collection, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, apperror.NewValidation("name", "Collection name is required")
	}
	return s.r.Update(c, id, userID, name)
}
