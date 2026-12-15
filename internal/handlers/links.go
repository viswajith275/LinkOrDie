package handlers

import (
	"errors"
	"link_or_die/internal/apperror"
	cemeteryPage "link_or_die/internal/components/cemetery"
	linkPage "link_or_die/internal/components/links"
	"link_or_die/internal/domains/collections"
	"link_or_die/internal/domains/links"
	"link_or_die/internal/services"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LinkHandler struct {
	svc         *services.LinkService
	collections *services.CollectionService
	activities  *services.ActivityService
	user        *services.UserService
}

func CreateLinkHandler(
	svc *services.LinkService,
	collections *services.CollectionService,
	activities *services.ActivityService,
	user *services.UserService,
) *LinkHandler {
	return &LinkHandler{
		svc:         svc,
		collections: collections,
		activities:  activities,
		user:        user,
	}
}

func (h *LinkHandler) List(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	state := validLinkState(strings.TrimSpace(c.Query("state")))
	offset, _ := strconv.Atoi(c.Query("offset"))
	if offset < 0 {
		offset = 0
	}
	const pageSize = 40

	views, err := h.svc.ListViewsPage(ctx, uid, state, pageSize+1, offset)
	if err != nil {
		handleError(c, err)
		return
	}
	hasMore := len(views) > pageSize
	if hasMore {
		views = views[:pageSize]
	}

	if isHTMX(c) && offset > 0 {
		render(c, http.StatusOK, linkPage.Rows(views, true, state, offset, hasMore))
		return
	}
	if isHTMX(c) && c.GetHeader("HX-Target") == "links-list" {
		render(c, http.StatusOK, linkPage.PagedList(views, true, state, offset, hasMore))
		return
	}

	u, err := h.user.GetUserById(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	cols, err := h.collections.List(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	render(c, http.StatusOK, linkPage.Page(linkPage.PageProps{
		UserName:    u.Username,
		Links:       views,
		ActiveState: state,
		HasMore:     hasMore,
		Offset:      offset,
		Form: linkPage.FormProps{
			Collections: cols,
		},
	}))
}

func (h *LinkHandler) New(c *gin.Context) {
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

	cols, err := h.collections.List(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	render(c, http.StatusOK, linkPage.NewPage(linkPage.NewPageProps{
		UserName: u.Username,
		Form: linkPage.FormProps{
			CollectionID: strings.TrimSpace(c.Query("collection_id")),
			Collections:  cols,
		},
	}))
}

func (h *LinkHandler) Create(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	rawURL := strings.TrimSpace(c.PostForm("url"))
	title := strings.TrimSpace(c.PostForm("title"))
	rawColID := strings.TrimSpace(c.PostForm("collection_id"))
	scope := c.Query("scope")

	req := links.CreateLinkRequest{
		URL:   rawURL,
		Title: title,
	}

	var validationMsg string
	if rawURL == "" {
		validationMsg = "URL is required."
	} else if rawColID != "" {
		colID, err := uuid.Parse(rawColID)
		if err != nil {
			validationMsg = "Invalid collection selected."
		} else {
			req.CollectionID = &colID
		}
	}

	var created *links.Link
	if validationMsg == "" {
		var err error
		created, err = h.svc.AddLink(ctx, uid, req)
		if err != nil {
			msg, handled := userFacingError(err, "You are already tracking this link.")
			if !handled {
				handleError(c, err)
				return
			}
			validationMsg = msg
		}
	}

	if validationMsg != "" {
		h.renderCreateError(c, uid, scope, rawColID, linkPage.FormProps{
			URL:          rawURL,
			Title:        title,
			CollectionID: rawColID,
			Error:        validationMsg,
		})
		return
	}

	if isHTMX(c) {
		if scope == "collection" && created.CollectionID != nil {
			col, err := h.collections.Get(ctx, uid, *created.CollectionID)
			if err != nil {
				handleError(c, err)
				return
			}
			colLinks, err := h.svc.ListByCollection(ctx, uid, *created.CollectionID)
			if err != nil {
				handleError(c, err)
				return
			}
			views := buildLinkViews(colLinks, []collections.Collection{*col}, "")
			render(c, http.StatusOK, linkPage.Section(linkPage.FormProps{
				CollectionID: col.ID.String(),
				PostURL:      "/links?scope=collection",
				Target:       "#links-section",
			}, views, "", false))
			return
		}

		views, err := h.svc.ListViews(ctx, uid, "")
		if err != nil {
			handleError(c, err)
			return
		}
		cols, err := h.collections.List(ctx, uid)
		if err != nil {
			handleError(c, err)
			return
		}
		render(c, http.StatusOK, linkPage.Section(linkPage.FormProps{
			Collections: cols,
		}, views, "", true))
		return
	}

	if scope == "collection" && created.CollectionID != nil {
		c.Redirect(http.StatusSeeOther, "/collections/"+created.CollectionID.String())
		return
	}
	c.Redirect(http.StatusSeeOther, "/links")
}

func (h *LinkHandler) renderCreateError(
	c *gin.Context,
	uid uuid.UUID,
	scope string,
	rawColID string,
	form linkPage.FormProps,
) {
	ctx := c.Request.Context()

	if isHTMX(c) {
		if scope == "collection" {
			if colID, err := uuid.Parse(rawColID); err == nil {
				col, colErr := h.collections.Get(ctx, uid, colID)
				if colErr != nil {
					handleError(c, colErr)
					return
				}
				colLinks, listErr := h.svc.ListByCollection(ctx, uid, colID)
				if listErr != nil {
					handleError(c, listErr)
					return
				}
				form.PostURL = "/links?scope=collection"
				form.Target = "#links-section"
				views := buildLinkViews(colLinks, []collections.Collection{*col}, "")
				render(c, http.StatusOK, linkPage.Section(form, views, "", false))
				return
			}
		}

		views, err := h.svc.ListViews(ctx, uid, "")
		if err != nil {
			handleError(c, err)
			return
		}
		cols, err := h.collections.List(ctx, uid)
		if err != nil {
			handleError(c, err)
			return
		}
		form.Collections = cols
		render(c, http.StatusOK, linkPage.Section(form, views, "", true))
		return
	}

	u, err := h.user.GetUserById(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}
	cols, err := h.collections.List(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}
	form.Collections = cols
	render(c, http.StatusUnprocessableEntity, linkPage.NewPage(linkPage.NewPageProps{
		UserName: u.Username,
		Form:     form,
	}))
}

func (h *LinkHandler) Show(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	h.renderDetail(c, uid, id, linkPage.EditFormProps{})
}

func (h *LinkHandler) Update(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	title := strings.TrimSpace(c.PostForm("title"))
	rawColID := strings.TrimSpace(c.PostForm("collection_id"))

	var colID *uuid.UUID
	if rawColID != "" {
		parsed, err := uuid.Parse(rawColID)
		if err != nil {
			h.renderDetail(c, uid, id, linkPage.EditFormProps{
				Title: title, CollectionID: rawColID, Error: "Invalid collection selected.",
			})
			return
		}
		colID = &parsed
	}

	if _, err := h.svc.Update(c.Request.Context(), uid, id, title, colID); err != nil {
		msg, handled := userFacingError(err, "You are already tracking this link.")
		if !handled {
			handleError(c, err)
			return
		}
		h.renderDetail(c, uid, id, linkPage.EditFormProps{
			Title: title, CollectionID: rawColID, Error: msg,
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/links/"+id.String())
}

func (h *LinkHandler) renderDetail(c *gin.Context, uid, id uuid.UUID, edit linkPage.EditFormProps) {
	ctx := c.Request.Context()

	u, err := h.user.GetUserById(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}

	link, err := h.svc.Get(ctx, uid, id)
	if err != nil {
		handleError(c, err)
		return
	}

	checks, err := h.activities.ListChecksByLink(ctx, uid, id, 0)
	if err != nil {
		handleError(c, err)
		return
	}

	transitions, err := h.activities.ListTransitionsByLink(ctx, uid, id, 0)
	if err != nil {
		handleError(c, err)
		return
	}

	var colName string
	if link.CollectionID != nil {
		col, colErr := h.collections.Get(ctx, uid, *link.CollectionID)
		if colErr != nil && !errors.Is(colErr, apperror.ErrNotFound) {
			handleError(c, colErr)
			return
		}
		if col != nil {
			colName = col.Name
		}
	}

	cols, err := h.collections.List(ctx, uid)
	if err != nil {
		handleError(c, err)
		return
	}
	if edit.Error == "" {
		edit.Title = ""
		if link.Title != nil {
			edit.Title = *link.Title
		}
		edit.CollectionID = ""
		if link.CollectionID != nil {
			edit.CollectionID = link.CollectionID.String()
		}
	}
	edit.Collections = cols

	render(c, http.StatusOK, linkPage.DetailPage(linkPage.DetailPageProps{
		UserName: u.Username,
		Detail: links.Detail{
			Link:           *link,
			CollectionName: colName,
			Checks:         checks,
			Transitions:    transitions,
		},
		Edit: edit,
	}))
}

func (h *LinkHandler) Delete(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), uid, id); err != nil {
		handleError(c, err)
		return
	}

	if isHTMX(c) {
		if c.Query("redirect") == "true" {
			c.Header("HX-Redirect", "/links")
		}
		c.Status(http.StatusOK)
		return
	}

	c.Redirect(http.StatusSeeOther, "/links")
}

func (h *LinkHandler) Cemetery(c *gin.Context) {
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

	deadLinks, err := h.svc.ListViews(ctx, uid, "dead")
	if err != nil {
		handleError(c, err)
		return
	}

	render(c, http.StatusOK, cemeteryPage.Page(cemeteryPage.PageProps{
		UserName: u.Username,
		Links:    deadLinks,
	}))
}
