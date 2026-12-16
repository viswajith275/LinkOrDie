package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"link_or_die/internal/checker"
	"link_or_die/internal/components/privacy"
	"link_or_die/internal/config"
	"link_or_die/internal/email"
	"link_or_die/internal/handlers"
	"link_or_die/internal/middleware"
	"link_or_die/internal/oauth"
	"link_or_die/internal/services"
	"link_or_die/internal/store"
	"link_or_die/internal/worker"

	"github.com/39george/scs_gin_adapter"
	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

func main() {

	cfg := config.LoadConfig()
	if cfg.AppEnv != "debug" && cfg.AppEnv != "prod" {
		panic("APP_ENV must be either debug or prod")
	}

	oauthCfg := config.LoadGoogleOAuthConfig()

	googleProvider, err := oauth.NewGoogleProvider(oauthCfg)

	if err != nil {
		panic(err)
	}

	db, err := store.ConnectDatabase(cfg.DatabaseURL)

	if err != nil {
		panic(err)
	}
	defer db.Close()
	// scs for session management
	sessionManager := scs.New()
	sessionManager.Store = pgxstore.New(db) // Background goroutine automatically cleans expired sessions
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.Cookie.Secure = cfg.AppEnv == "prod" // Set to true in prod
	sessionManager.Cookie.SameSite = http.SameSiteLaxMode

	adapter := scs_gin_adapter.New(sessionManager)

	userRepo := store.CreateUserRepo(db)
	collectionRepo := store.CreateCollectionRepo(db)
	linkRepo := store.CreateLinkRepo(db)
	dashboardRepo := store.CreateDashboardRepo(db)
	activityRepo := store.CreateActivityRepo(db)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	linkWorker := worker.NewWorker(db, linkRepo, checker.NewChecker(cfg), cfg, slog.Default())
	var background sync.WaitGroup
	background.Add(1)
	go func() {
		defer background.Done()
		slog.Info("link checker started", "interval", cfg.Interval)
		if err := linkWorker.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("link checker stopped", "err", err)
		}
	}()

	mailer, err := email.NewConfiguredClient(
		cfg.ResendAPIKey, cfg.ResendFrom,
		cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom,
	)
	if err != nil {
		slog.Error("email worker disabled by email configuration", "err", err)
	} else if mailer == nil {
		slog.Info("email worker disabled", "reason", "email delivery is not configured")
	} else {
		emailWorker := worker.NewEmailWorker(db, activityRepo, mailer, cfg, slog.Default())
		background.Add(1)
		go func() {
			defer background.Done()
			if err := emailWorker.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				slog.Error("email worker stopped", "err", err)
			}
		}()
	}

	authService := services.CreateAuthService(userRepo)
	userService := services.CreateUserService(userRepo)
	collectionService := services.CreateCollectionService(collectionRepo)
	linkService := services.CreateLinkService(linkRepo, collectionRepo)
	dashboardService := services.CreateDashboardService(dashboardRepo)
	activityService := services.CreateActivityService(activityRepo)

	authHandler := handlers.CreateAuthHandler(cfg, adapter, googleProvider, authService)
	dashboardHandler := handlers.CreateDashboardHandler(userService, dashboardService, collectionService, linkService, activityService)
	collectionHandler := handlers.CreateCollectionHandler(collectionService, linkService, userService)
	linkHandler := handlers.CreateLinkHandler(linkService, collectionService, activityService, userService)
	activityHandler := handlers.CreateActivityHandler(activityService)

	r := gin.Default()
	r.Use(adapter.LoadAndSave)
	r.Use(middleware.CSRF(cfg.CSRFSecret, cfg.AppEnv == "prod"))
	r.Static("/static", "./static")

	r.GET("/", authHandler.Landing)
	r.GET("/privacy", func(c *gin.Context) {
		if err := privacy.Page().Render(c.Request.Context(), c.Writer); err != nil {
			_ = c.Error(err)
		}
	})
	r.GET("/health", authHandler.HealthHandler)
	r.GET("/login", authHandler.Login)
	r.POST("/login", authHandler.LoginWithPassword)
	r.GET("/register", authHandler.Register)
	r.POST("/register", authHandler.RegisterWithPassword)
	r.GET("/auth/google", authHandler.GoogleLogin)
	r.GET("/auth/google/callback", authHandler.GoogleCallback)

	authed := r.Group("/")
	authed.Use(middleware.AuthRequired(adapter))
	{
		authed.POST("/logout", authHandler.Logout)

		authed.GET("/dashboard", dashboardHandler.Dashboard)
		authed.GET("/dashboard/stats", dashboardHandler.Stats)

		authed.GET("/collections", collectionHandler.List)
		authed.GET("/collections/new", collectionHandler.New)
		authed.POST("/collections", collectionHandler.Create)
		authed.GET("/collections/:id", collectionHandler.Show)
		authed.POST("/collections/:id", collectionHandler.Update)
		authed.PUT("/collections/:id", collectionHandler.Update)

		authed.GET("/links", linkHandler.List)
		authed.GET("/links/new", linkHandler.New)
		authed.POST("/links", linkHandler.Create)
		authed.GET("/links/:id", linkHandler.Show)
		authed.POST("/links/:id", linkHandler.Update)
		authed.PUT("/links/:id", linkHandler.Update)
		authed.DELETE("/links/:id", linkHandler.Delete)
		authed.POST("/links/:id/delete", linkHandler.Delete)
		authed.GET("/links/:id/checks", activityHandler.LinkChecks)
		authed.GET("/links/:id/transitions", activityHandler.LinkTransitions)

		authed.GET("/cemetery", linkHandler.Cemetery)

		authed.GET("/activity/checks", activityHandler.Checks)
		authed.GET("/activity/transitions", activityHandler.Transitions)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		err := srv.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serverErr <- err
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErr:
		if err != nil {
			slog.Error("http server stopped", "err", err)
			stop()
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown", "err", err)
	}
	stop()
	background.Wait()
}
