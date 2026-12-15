package handlers

import (
	collectionPage "link_or_die/internal/components/collections"
	linkview "link_or_die/internal/components/links"
	"link_or_die/internal/domains/collections"
	"link_or_die/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CollectionHandler struct {
	svc   *services.CollectionService
	links *services.LinkService
	user  *services.UserService
}

func CreateCollectionHandler(
	svc *services.CollectionService,
	links *services.LinkService,
	user *services.UserService,
) *CollectionHandler {
	return &CollectionHandler{
		svc:   svc,
		links: links,
		user:  user,
	}
}

func (h *CollectionHandler) List(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	u, err := h.user.GetUserById(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	offset, _ := strconv.Atoi(c.Query("offset"))
	if offset < 0 {
		offset = 0
	}
	const pageSize = 40
	summaries, err := h.svc.ListSummariesPage(ctx, uid, pageSize+1, offset)
	if err != nil {
		handleError(c, err)
		return
	}
	hasMore := len(summaries) > pageSize
	if hasMore {
		summaries = summaries[:pageSize]
	}
	if isHTMX(c) && offset > 0 {
		render(c, http.StatusOK, collectionPage.CollectionRows(summaries, offset, hasMore))
		return
	}

	render(c, http.StatusOK, collectionPage.Page(collectionPage.PageProps{
		UserName:    u.Username,
		Collections: summaries,
		HasMore:     hasMore,
		Offset:      offset,
	}))
}

func (h *CollectionHandler) New(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}

	u, err := h.user.GetUserById(c.Request.Context(), uid)
	if err != nil {
		handleError(c, err)
		return
	}

	render(c, http.StatusOK, collectionPage.NewPage(collectionPage.NewPageProps{
		UserName: u.Username,
	}))
}

func (h *CollectionHandler) Create(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	var req collections.CreateCollectionRequest
	_ = c.ShouldBind(&req)

	_, err := h.svc.CreateCollection(ctx, uid, req)
	if err != nil {
		msg, handled := userFacingError(err, "A collection with that name already exists.")
		if !handled {
			handleError(c, err)
			return
		}

		form := collectionPage.FormProps{Name: req.Name, Error: msg}
		if isHTMX(c) {
			summaries, listErr := h.loadSummaries(c, uid)
			if listErr != nil {
				handleError(c, listErr)
				return
			}
			render(c, http.StatusOK, collectionPage.Section(collectionPage.PageProps{
				Collections: summaries,
				Form:        form,
			}))
			return
		}

		u, userErr := h.user.GetUserById(ctx, uid)
		if userErr != nil {
			handleError(c, userErr)
			return
		}
		render(c, http.StatusUnprocessableEntity, collectionPage.NewPage(collectionPage.NewPageProps{
			UserName: u.Username,
			Form:     form,
		}))
		return
	}

	if isHTMX(c) {
		summaries, listErr := h.loadSummaries(c, uid)
		if listErr != nil {
			handleError(c, listErr)
			return
		}
		render(c, http.StatusOK, collectionPage.Section(collectionPage.PageProps{
			Collections: summaries,
		}))
		return
	}

	c.Redirect(http.StatusSeeOther, "/collections")
}

func (h *CollectionHandler) Show(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	ctx := c.Request.Context()

	u, err := h.user.GetUserById(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	col, err := h.svc.Get(ctx, uid, id)
	if err != nil {
		handleError(c, err)
		return
	}

	colLinks, err := h.links.ListByCollection(ctx, uid, id)
	if err != nil {
		handleError(c, err)
		return
	}

	views := buildLinkViews(colLinks, []collections.Collection{*col}, "")

	render(c, http.StatusOK, collectionPage.DetailPage(collectionPage.DetailProps{
		UserName:   u.Username,
		Collection: *col,
		Links:      views,
		LinkForm: linkview.FormProps{
			CollectionID: col.ID.String(),
			PostURL:      "/links?scope=collection",
			Target:       "#links-section",
		},
	}))
}

func (h *CollectionHandler) Update(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	ctx := c.Request.Context()

	var req collections.CreateCollectionRequest
	_ = c.ShouldBind(&req)

	updated, err := h.svc.Update(ctx, uid, id, req)
	if err != nil {
		msg, handled := userFacingError(err, "A collection with that name already exists.")
		if !handled {
			handleError(c, err)
			return
		}

		col, getErr := h.svc.Get(ctx, uid, id)
		if getErr != nil {
			handleError(c, getErr)
			return
		}

		renameForm := collectionPage.FormProps{Name: req.Name, Error: msg}
		if isHTMX(c) {
			render(c, http.StatusOK, collectionPage.Header(*col, renameForm))
			return
		}

		u, userErr := h.user.GetUserById(ctx, uid)
		if userErr != nil {
			handleError(c, userErr)
			return
		}
		colLinks, listErr := h.links.ListByCollection(ctx, uid, id)
		if listErr != nil {
			handleError(c, listErr)
			return
		}
		views := buildLinkViews(colLinks, []collections.Collection{*col}, "")
		render(c, http.StatusUnprocessableEntity, collectionPage.DetailPage(collectionPage.DetailProps{
			UserName:   u.Username,
			Collection: *col,
			Links:      views,
			RenameForm: renameForm,
			LinkForm: linkview.FormProps{
				CollectionID: col.ID.String(),
				PostURL:      "/links?scope=collection",
				Target:       "#links-section",
			},
		}))
		return
	}

	if isHTMX(c) {
		render(c, http.StatusOK, collectionPage.Header(*updated, collectionPage.FormProps{}))
		return
	}

	c.Redirect(http.StatusSeeOther, "/collections/"+id.String())
}

func (h *CollectionHandler) loadSummaries(c *gin.Context, uid uuid.UUID) ([]collections.Summary, error) {
	return h.svc.ListSummaries(c.Request.Context(), uid)
}
