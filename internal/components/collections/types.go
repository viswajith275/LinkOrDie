package collections

import (
	linkview "link_or_die/internal/components/links"
	domain "link_or_die/internal/domains/collections"
	linkdomain "link_or_die/internal/domains/links"
	"strconv"
)

// PageProps is the data a page needs. Keep view data out of domain entities.
type PageProps struct {
	UserName    string
	Collections []domain.Summary
	HasMore     bool
	Offset      int
	Form        FormProps
}

type FormProps struct {
	Name  string
	Error string
}

type NewPageProps struct {
	UserName string
	Form     FormProps
}

type DetailProps struct {
	UserName   string
	Collection domain.Collection
	Links      []linkdomain.View
	RenameForm FormProps
	LinkForm   linkview.FormProps
}

func pluralize(n int, singular string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + singular + "s"
}
