package handlers

import (
	"bytes"
	"context"
	"link_or_die/internal/components/activity"
	collectionPage "link_or_die/internal/components/collections"
	dashboardPage "link_or_die/internal/components/dashboard"
	linkPage "link_or_die/internal/components/links"
	"link_or_die/internal/domains/collections"
	"link_or_die/internal/domains/dashboard"
	"link_or_die/internal/domains/links"
	"link_or_die/internal/middleware"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/39george/scs_gin_adapter"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestGinRoutesDoNotPanicAndMatchStaticOverParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/collections", func(c *gin.Context) { c.String(http.StatusOK, "list") })
	r.GET("/collections/new", func(c *gin.Context) { c.String(http.StatusOK, "new") })
	r.POST("/collections", func(c *gin.Context) { c.String(http.StatusOK, "create") })
	r.GET("/collections/:id", func(c *gin.Context) { c.String(http.StatusOK, "show:"+c.Param("id")) })
	r.POST("/collections/:id", func(c *gin.Context) { c.String(http.StatusOK, "update:"+c.Param("id")) })
	r.PUT("/collections/:id", func(c *gin.Context) { c.String(http.StatusOK, "put:"+c.Param("id")) })

	r.GET("/links", func(c *gin.Context) { c.String(http.StatusOK, "links-list") })
	r.GET("/links/new", func(c *gin.Context) { c.String(http.StatusOK, "links-new") })
	r.POST("/links", func(c *gin.Context) { c.String(http.StatusOK, "links-create") })
	r.GET("/links/:id", func(c *gin.Context) { c.String(http.StatusOK, "links-show:"+c.Param("id")) })
	r.POST("/links/:id", func(c *gin.Context) { c.String(http.StatusOK, "links-update:"+c.Param("id")) })
	r.DELETE("/links/:id", func(c *gin.Context) { c.String(http.StatusOK, "links-delete:"+c.Param("id")) })
	r.POST("/links/:id/delete", func(c *gin.Context) { c.String(http.StatusOK, "links-post-delete:"+c.Param("id")) })
	r.GET("/links/:id/checks", func(c *gin.Context) { c.String(http.StatusOK, "links-checks:"+c.Param("id")) })
	r.GET("/links/:id/transitions", func(c *gin.Context) { c.String(http.StatusOK, "links-transitions:"+c.Param("id")) })

	cases := []struct {
		method string
		path   string
		want   string
	}{
		{"GET", "/collections/new", "new"},
		{"GET", "/collections/123", "show:123"},
		{"GET", "/links/new", "links-new"},
		{"GET", "/links/456", "links-show:456"},
		{"POST", "/links/456", "links-update:456"},
		{"GET", "/links/456/checks", "links-checks:456"},
		{"GET", "/links/456/transitions", "links-transitions:456"},
		{"DELETE", "/links/456", "links-delete:456"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK || w.Body.String() != tc.want {
			t.Fatalf("%s %s = %d %q, want 200 %q", tc.method, tc.path, w.Code, w.Body.String(), tc.want)
		}
	}
}

func TestAuthMiddlewareHTMXRedirect(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sm := scs.New()
	adapter := scs_gin_adapter.New(sm)

	r := gin.New()
	r.Use(adapter.LoadAndSave)
	authed := r.Group("/")
	authed.Use(middleware.AuthRequired(adapter))
	authed.GET("/dashboard", func(c *gin.Context) { c.Status(http.StatusOK) })

	// Browser request redirects 303
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Fatalf("browser unauth = %d loc=%q, want 303 /login", w.Code, w.Header().Get("Location"))
	}

	// HTMX request sets HX-Redirect
	htmxReq := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	htmxReq.Header.Set("HX-Request", "true")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, htmxReq)
	if w2.Code != http.StatusUnauthorized || w2.Header().Get("HX-Redirect") != "/login" {
		t.Fatalf("htmx unauth = %d hx=%q, want 401 HX-Redirect=/login", w2.Code, w2.Header().Get("HX-Redirect"))
	}
}

func TestParseLimitQueryClamps(t *testing.T) {
	gin.SetMode(gin.TestMode)

	huge, _ := gin.CreateTestContext(httptest.NewRecorder())
	huge.Request = httptest.NewRequest(http.MethodGet, "/activity/checks?limit=2000000000", nil)
	if got := parseLimitQuery(huge); got != 100 {
		t.Fatalf("parseLimitQuery(huge) = %d, want 100", got)
	}

	ten, _ := gin.CreateTestContext(httptest.NewRecorder())
	ten.Request = httptest.NewRequest(http.MethodGet, "/activity/checks?limit=10", nil)
	if got := parseLimitQuery(ten); got != 10 {
		t.Fatalf("parseLimitQuery(10) = %d, want 10", got)
	}
}

func TestBuildLinkViews(t *testing.T) {
	colA := uuid.New()
	colB := uuid.New()
	cols := []collections.Collection{
		{ID: colA, Name: "Prod", CreatedAt: time.Now()},
		{ID: colB, Name: "Docs", CreatedAt: time.Now()},
	}
	allLinks := []links.Link{
		{ID: uuid.New(), CollectionID: &colA, State: "alive", Host: "a.com", URL: "https://a.com"},
		{ID: uuid.New(), CollectionID: &colA, State: "dead", Host: "b.com", URL: "https://b.com"},
		{ID: uuid.New(), CollectionID: nil, State: "dead", Host: "c.com", URL: "https://c.com"},
	}

	deadViews := buildLinkViews(allLinks, cols, "dead")
	if len(deadViews) != 2 {
		t.Fatalf("len(deadViews) = %d, want 2", len(deadViews))
	}
	if deadViews[0].CollectionName != "Prod" || deadViews[1].CollectionName != "" {
		t.Fatalf("unexpected collection names: %+v", deadViews)
	}
}

func TestTemplComponentsRenderHTMXAttributes(t *testing.T) {
	ctx := context.Background()
	colID := uuid.New()
	linkID := uuid.New()

	var buf bytes.Buffer
	err := dashboardPage.Page(dashboard.DashboardView{
		UserName: "alice",
		Email:    "alice@example.com",
		Stats:    dashboard.Stats{Total: 1, Alive: 1},
	}).Render(ctx, &buf)
	if err != nil {
		t.Fatalf("dashboard render: %v", err)
	}
	html := buf.String()
	for _, want := range []string{
		"htmx.org",
		`hx-get="/dashboard/stats"`,
		`hx-get="/activity/checks?limit=10"`,
		`hx-get="/activity/transitions?limit=10"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("dashboard html missing %q", want)
		}
	}

	buf.Reset()
	err = collectionPage.DetailPage(collectionPage.DetailProps{
		UserName:   "alice",
		Collection: collections.Collection{ID: colID, Name: "Prod", CreatedAt: time.Now()},
		LinkForm: linkPage.FormProps{
			CollectionID: colID.String(),
			PostURL:      "/links?scope=collection",
			Target:       "#links-section",
		},
	}).Render(ctx, &buf)
	if err != nil {
		t.Fatalf("collection detail render: %v", err)
	}
	if !strings.Contains(buf.String(), `hx-post="/collections/`+colID.String()+`"`) {
		t.Fatalf("collection detail missing hx-post rename attribute")
	}

	buf.Reset()
	err = linkPage.DetailPage(linkPage.DetailPageProps{
		UserName: "alice",
		Detail: links.Detail{
			Link: links.Link{ID: linkID, URL: "https://example.com", Host: "example.com", State: "alive"},
		},
	}).Render(ctx, &buf)
	if err != nil {
		t.Fatalf("link detail render: %v", err)
	}
	for _, want := range []string{
		`hx-delete="/links/` + linkID.String() + `?redirect=true"`,
		`action="/links/` + linkID.String() + `"`,
		`hx-get="/links/` + linkID.String() + `/checks"`,
		`hx-get="/links/` + linkID.String() + `/transitions"`,
	} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("link detail html missing %q", want)
		}
	}

	buf.Reset()
	err = activity.ChecksList(nil, "/activity/checks", true).Render(ctx, &buf)
	if err != nil {
		t.Fatalf("activity checks render: %v", err)
	}
	if !strings.Contains(buf.String(), `hx-get="/activity/checks"`) {
		t.Fatalf("activity checks missing hx-get refresh")
	}
}
