package handlers

import (
	"errors"
	"link_or_die/internal/apperror"
	"link_or_die/internal/domains/collections"
	"link_or_die/internal/domains/links"
	"log"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get("userID")
	if !exists {
		if isHTMX(c) {
			c.Header("HX-Redirect", "/login")
			c.AbortWithStatus(http.StatusUnauthorized)
			return uuid.Nil, false
		}
		c.Redirect(http.StatusSeeOther, "/login")
		return uuid.Nil, false
	}
	uid, ok := val.(uuid.UUID)
	if !ok {
		c.Redirect(http.StatusSeeOther, "/login")
		return uuid.Nil, false
	}
	return uid, true
}

func isHTMX(c *gin.Context) bool {
	return c.GetHeader("HX-Request") == "true"
}

func validLinkState(state string) string {
	switch state {
	case "alive", "flaky", "dead", "pending":
		return state
	}
	return ""
}

func render(c *gin.Context, status int, comp templ.Component) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(status)
	if err := comp.Render(c.Request.Context(), c.Writer); err != nil {
		log.Printf("template render error: %v", err)
	}
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		c.String(http.StatusNotFound, "Not found")
		return uuid.Nil, false
	}
	return id, true
}

func parseLimitQuery(c *gin.Context) int {
	const maxLimit = 100

	raw := c.Query("limit")
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0
	}
	if n > maxLimit {
		return maxLimit
	}
	return n
}

func handleError(c *gin.Context, err error) {
	if !HTTPrespondError(c, err) {
		internalError(c, err)
	}
}

func userFacingError(err error, conflictMsg string) (string, bool) {
	var ve *apperror.ValidationError
	if errors.As(err, &ve) {
		return ve.Message, true
	}
	if errors.Is(err, apperror.ErrInvalidURL) {
		return "Please enter a valid http or https URL.", true
	}
	if errors.Is(err, apperror.ErrConflict) {
		return conflictMsg, true
	}
	return "", false
}

func buildLinkViews(allLinks []links.Link, cols []collections.Collection, stateFilter string) []links.View {
	colNames := make(map[uuid.UUID]string, len(cols))
	for _, col := range cols {
		colNames[col.ID] = col.Name
	}

	views := make([]links.View, 0, len(allLinks))
	for _, l := range allLinks {
		if stateFilter != "" && l.State != stateFilter {
			continue
		}
		var colName string
		if l.CollectionID != nil {
			colName = colNames[*l.CollectionID]
		}
		views = append(views, links.View{
			Link:           l,
			CollectionName: colName,
		})
	}
	return views
}
