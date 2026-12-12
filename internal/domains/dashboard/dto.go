package dashboard

import (
	"time"

	"link_or_die/internal/domains/collections"
	"link_or_die/internal/domains/links"

	"github.com/google/uuid"
)

type Stats struct {
	Total         int
	Alive         int
	Flaky         int
	Dead          int
	Pending       int
	Collections   int
	InCollections int
	Uncollected   int
}

// Notification is a recent state change, ready to render on the dashboard.
type Notification struct {
	LinkID     uuid.UUID
	LinkTitle  string
	FromState  string
	ToState    string
	OccurredAt time.Time
}

type DashboardView struct {
	UserName      string
	Email         string
	Stats         Stats
	Collections   []collections.Summary
	RecentLinks   []links.View
	Notifications []Notification
}
