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
	raw := c.Query("limit")
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0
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

func buildCollectionSummaries(cols []collections.Collection, allLinks []links.Link) []collections.Summary {
	type counts struct {
		total int
		dead  int
	}
	byCol := make(map[uuid.UUID]counts, len(cols))
	for _, l := range allLinks {
		if l.CollectionID == nil {
			continue
		}
		cnt := byCol[*l.CollectionID]
		cnt.total++
		if l.State == "dead" {
			cnt.dead++
		}
		byCol[*l.CollectionID] = cnt
	}

	summaries := make([]collections.Summary, 0, len(cols))
	for _, col := range cols {
		cnt := byCol[col.ID]
		summaries = append(summaries, collections.Summary{
			Collection: col,
			Links:      cnt.total,
			Dead:       cnt.dead,
		})
	}
	return summaries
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
