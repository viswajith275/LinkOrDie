package handlers

import (
	activityPage "link_or_die/internal/components/activity"
	"link_or_die/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ActivityHandler struct {
	svc *services.ActivityService
}

func CreateActivityHandler(svc *services.ActivityService) *ActivityHandler {
	return &ActivityHandler{svc: svc}
}

func (h *ActivityHandler) Checks(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	limit := parseLimitQuery(c)

	checks, err := h.svc.ListChecks(c.Request.Context(), uid, limit)
	if err != nil {
		handleError(c, err)
		return
	}

	refreshURL := "/activity/checks"
	if limit > 0 {
		refreshURL += "?limit=" + strconv.Itoa(limit)
	}
	render(c, http.StatusOK, activityPage.ChecksList(checks, refreshURL, true))
}

func (h *ActivityHandler) Transitions(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	limit := parseLimitQuery(c)

	transitions, err := h.svc.ListTransitions(c.Request.Context(), uid, limit)
	if err != nil {
		handleError(c, err)
		return
	}

	refreshURL := "/activity/transitions"
	if limit > 0 {
		refreshURL += "?limit=" + strconv.Itoa(limit)
	}
	render(c, http.StatusOK, activityPage.TransitionsList(transitions, refreshURL, true))
}

func (h *ActivityHandler) LinkChecks(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	linkID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	limit := parseLimitQuery(c)

	checks, err := h.svc.ListChecksByLink(c.Request.Context(), uid, linkID, limit)
	if err != nil {
		handleError(c, err)
		return
	}

	refreshURL := "/links/" + linkID.String() + "/checks"
	if limit > 0 {
		refreshURL += "?limit=" + strconv.Itoa(limit)
	}
	render(c, http.StatusOK, activityPage.ChecksList(checks, refreshURL, false))
}

func (h *ActivityHandler) LinkTransitions(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	linkID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	limit := parseLimitQuery(c)

	transitions, err := h.svc.ListTransitionsByLink(c.Request.Context(), uid, linkID, limit)
	if err != nil {
		handleError(c, err)
		return
	}

	refreshURL := "/links/" + linkID.String() + "/transitions"
	if limit > 0 {
		refreshURL += "?limit=" + strconv.Itoa(limit)
	}
	render(c, http.StatusOK, activityPage.TransitionsList(transitions, refreshURL, false))
}
