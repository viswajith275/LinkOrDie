package collections

import (
	domain "link_or_die/internal/domains/collections"
	"strconv"
)

// PageProps is the data a page needs. Keep view data out of domain entities.
type PageProps struct {
	UserName    string
	Collections []domain.Summary
}

func pluralize(n int, singular string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + singular + "s"
}
