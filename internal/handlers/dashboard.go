package handlers

import (
	dashboardPage "link_or_die/internal/components/dashboard"
	"link_or_die/internal/domains/dashboard"
	"link_or_die/internal/services"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	user        *services.UserService
	dashboard   *services.DashboardService
	collections *services.CollectionService
	links       *services.LinkService
}

func CreateDashboardHandler(
	user *services.UserService,
	dashboardSvc *services.DashboardService,
	collections *services.CollectionService,
	links *services.LinkService,
) *DashboardHandler {
	return &DashboardHandler{
		user:        user,
		dashboard:   dashboardSvc,
		collections: collections,
		links:       links,
	}
}

func (d *DashboardHandler) Dashboard(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()

	u, err := d.user.GetUserById(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	stats, err := d.dashboard.Stats(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	cols, err := d.collections.List(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	allLinks, err := d.links.List(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	summaries := buildCollectionSummaries(cols, allLinks)

	sort.Slice(allLinks, func(i, j int) bool {
		return allLinks[i].CreatedAt.After(allLinks[j].CreatedAt)
	})
	if len(allLinks) > 10 {
		allLinks = allLinks[:10]
	}
	recentLinks := buildLinkViews(allLinks, cols, "")

	render(c, http.StatusOK, dashboardPage.Page(dashboard.DashboardView{
		UserName:    u.Username,
		Email:       u.Email,
		Stats:       *stats,
		Collections: summaries,
		RecentLinks: recentLinks,
	}))
}

func (d *DashboardHandler) Stats(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}

	stats, err := d.dashboard.Stats(c.Request.Context(), uid)
	if err != nil {
		handleError(c, err)
		return
	}

	render(c, http.StatusOK, dashboardPage.Stats(*stats))
}
