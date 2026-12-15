package services

import (
	"context"
	"link_or_die/internal/apperror"
	"link_or_die/internal/domains/links"
	"link_or_die/internal/store"
	"strings"

	"github.com/google/uuid"
)

type LinkService struct {
	r  *store.LinkRepository
	cr *store.CollectionRepository
}

func CreateLinkService(r *store.LinkRepository, cr *store.CollectionRepository) *LinkService {
	return &LinkService{r: r,
		cr: cr}
}

func (s *LinkService) AddLink(c context.Context, userID uuid.UUID, req links.CreateLinkRequest) (*links.Link, error) {

	normalised_url, host, hash, err := links.Normalize(req.URL)

	if err != nil {
		return nil, err
	}

	link := &links.Link{
		UserID:        userID,
		URL:           req.URL,
		NormalizedURL: normalised_url,
		Host:          host,
		URLHash:       hash,
	}

	if req.Title != "" {
		title := req.Title
		link.Title = &title
	}

	if req.CollectionID != nil {
		ok, err := s.cr.ExistsForUser(c, userID, *req.CollectionID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, apperror.NewValidation("collection_id", "collection not found")
		}
		link.CollectionID = req.CollectionID
	}

	return s.r.Create(c, link)

}

func (s *LinkService) ListByCollection(c context.Context, userID, collectionID uuid.UUID) ([]links.Link, error) {
	return s.r.ListByCollection(c, userID, collectionID)
}

func (s *LinkService) ListViews(c context.Context, userID uuid.UUID, state string) ([]links.View, error) {
	return s.r.ListViews(c, userID, state)
}

func (s *LinkService) ListViewsPage(c context.Context, userID uuid.UUID, state string, limit, offset int) ([]links.View, error) {
	return s.r.ListViewsPage(c, userID, state, limit, offset)
}

func (s *LinkService) ListRecentViews(c context.Context, userID uuid.UUID, limit int) ([]links.View, error) {
	return s.r.ListRecentViews(c, userID, limit)
}

func (s *LinkService) Update(c context.Context, userID, linkID uuid.UUID, title string, collectionID *uuid.UUID) (*links.Link, error) {
	if collectionID != nil {
		ok, err := s.cr.ExistsForUser(c, userID, *collectionID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, apperror.NewValidation("collection_id", "collection not found")
		}
	}

	var t *string
	if trimmed := strings.TrimSpace(title); trimmed != "" {
		t = &trimmed
	}
	return s.r.Update(c, userID, linkID, t, collectionID)
}

func (s *LinkService) Get(c context.Context, userID, linkID uuid.UUID) (*links.Link, error) {
	return s.r.FindByID(c, linkID, userID)
}

func (s *LinkService) Delete(c context.Context, userID, linkID uuid.UUID) error {
	return s.r.Delete(c, userID, linkID)
}
