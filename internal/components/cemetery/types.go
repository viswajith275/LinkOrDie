package cemetery

import (
	"fmt"
	domain "link_or_die/internal/domains/links"
	"time"
)

type PageProps struct {
	UserName string
	Links    []domain.View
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
