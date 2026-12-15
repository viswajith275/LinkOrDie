package links

import (
	"fmt"
	"link_or_die/internal/domains/collections"
	domain "link_or_die/internal/domains/links"
	"time"
)

type FormProps struct {
	URL          string
	Title        string
	CollectionID string
	Collections  []collections.Collection
	Error        string
	Target       string
	PostURL      string
}

type PageProps struct {
	UserName    string
	Links       []domain.View
	ActiveState string
	HasMore     bool
	Offset      int
	Form        FormProps
}

type NewPageProps struct {
	UserName string
	Form     FormProps
}

type DetailPageProps struct {
	UserName string
	Detail   domain.Detail
	Edit     EditFormProps
}

type EditFormProps struct {
	Title        string
	CollectionID string
	Collections  []collections.Collection
	Error        string
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Format("2006-01-02 15:04:05")
}

func derefString(s *string) string {
	if s == nil || *s == "" {
		return "-"
	}
	return *s
}

func formatStatus(code *int32) string {
	if code == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *code)
}

func filterClass(active, state string) string {
	if active == state {
		return "active"
	}
	return ""
}

func stateClass(state string) string {
	switch state {
	case "alive", "flaky", "dead", "pending":
		return "badge badge--" + state
	default:
		return "badge"
	}
}
