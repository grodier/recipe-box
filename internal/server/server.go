// Package server is the app's HTTP server.
package server

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/assets"
	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/fetch"
	"github.com/grodier/recipe-box/internal/ratelimit"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/ui"
	"github.com/grodier/recipe-box/internal/webpage"
	"github.com/grodier/recipe-box/web"
)

const shutdownTimeout = 30 * time.Second

type Config struct {
	Port    int
	Env     string
	Version string
	// SignupEmails is the sign-up list: the emails, separated by commas, that
	// can sign up without an invite. Empty means none can.
	SignupEmails string
	// ProxyHops is how many reverse proxies in front of the app append to
	// X-Forwarded-For; 0 ignores the header (see clientip.FromRequest).
	ProxyHops int
}

// AccountStore is what the server needs of psql.AccountStore.
type AccountStore interface {
	CreateWithPassword(ctx context.Context, name, email, password string) (string, error)
	Authenticate(ctx context.Context, email, password string) (account.Account, error)
	Get(ctx context.Context, id string) (account.Account, error)
}

// SpaceStore is what the server needs of psql.SpaceStore.
type SpaceStore interface {
	List(ctx context.Context, accountID string) ([]space.Space, error)
	CreateShared(ctx context.Context, accountID string, key tid.TID, name string, makeDefault bool) error
	SetDefault(ctx context.Context, accountID, spaceID string) error
	Members(ctx context.Context, spaceID string) ([]account.Account, error)
}

// RecipeStore is what the server needs of psql.RecipeStore.
type RecipeStore interface {
	Create(ctx context.Context, r recipe.Recipe) error
	Get(ctx context.Context, spaceID string, id tid.TID) (recipe.Recipe, error)
	SaveVersion(ctx context.Context, v recipe.Version) error
	GetFirstVersion(ctx context.Context, spaceID string, id tid.TID) (recipe.Recipe, error)
	GetVersion(ctx context.Context, spaceID string, id, versionTID tid.TID) (recipe.Recipe, error)
	List(ctx context.Context, spaceIDs []string) ([]recipe.Recipe, error)
}

type CookStore interface {
	Create(ctx context.Context, c cook.Cook, newRecipe *recipe.Recipe, reaction *cook.Reaction) error
	Get(ctx context.Context, spaceID string, id tid.TID) (cook.Cook, error)
	ListForRecipe(ctx context.Context, spaceID string, recipeTID tid.TID) ([]cook.Cook, error)
	ListForDays(ctx context.Context, spaceIDs []string, first, last time.Time) ([]cook.Cook, error)
	SaveDate(ctx context.Context, spaceID string, id tid.TID, date time.Time) error
	Delete(ctx context.Context, spaceID string, id tid.TID) error
	SaveStars(ctx context.Context, r cook.Reaction) error
	SaveNote(ctx context.Context, r cook.Reaction) error
	ListReactions(ctx context.Context, cooks []cook.Cook) ([]cook.Reaction, error)
}

// Stores are where the server reads and writes the app's data. Tests of pages
// that need no data can leave them nil.
type Stores struct {
	Accounts AccountStore
	Spaces   SpaceStore
	Recipes  RecipeStore
	Cooks    CookStore
}

type Server struct {
	config       Config
	signupEmails map[string]bool
	logger       *slog.Logger
	sessions     *scs.SessionManager
	accounts     AccountStore
	spaces       SpaceStore
	recipes      RecipeStore
	cooks        CookStore
	static       *assets.Assets
	templates    *template.Template
	now          func() time.Time
	readPage     func(ctx context.Context, link string) (webpage.Details, error)

	loginLimiter        *ratelimit.Limiter
	loginFailureLimiter *ratelimit.Limiter
	signupLimiter       *ratelimit.Limiter
	warnedProxyHops     sync.Once
}

// New panics if the embedded build or templates don't load: both are compiled
// in, so that's a build error.
func New(cfg Config, logger *slog.Logger, sessions *scs.SessionManager, stores Stores) *Server {
	static := assets.MustLoad(web.Dist)
	funcs := template.FuncMap{
		"assets":       static.Tags,
		"avatarLetter": avatarLetter,
	}
	signupEmails := map[string]bool{}
	for e := range strings.SplitSeq(cfg.SignupEmails, ",") {
		if e := account.EmailSubject(e); e != "" {
			signupEmails[e] = true
		}
	}
	client := fetch.NewClient()
	s := &Server{
		config:       cfg,
		signupEmails: signupEmails,
		logger:       logger,
		sessions:     sessions,
		accounts:     stores.Accounts,
		spaces:       stores.Spaces,
		recipes:      stores.Recipes,
		cooks:        stores.Cooks,
		static:       static,
		templates:    template.Must(template.New("").Funcs(funcs).ParseFS(ui.Templates, "templates/*.html")),
		now:          time.Now,
		readPage: func(ctx context.Context, link string) (webpage.Details, error) {
			return webpage.Read(ctx, client, link)
		},

		loginLimiter:        ratelimit.New(20, 10*time.Minute),
		loginFailureLimiter: ratelimit.New(10, 15*time.Minute),
		signupLimiter:       ratelimit.New(10, time.Hour),
	}
	sessions.ErrorFunc = s.serverError
	return s
}

// Serve runs until ctx is canceled, then waits up to 30 seconds for requests
// in flight.
func (s *Server) Serve(ctx context.Context) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", s.config.Port),
		Handler:           s.Handler(),
		ErrorLog:          slog.NewLogLogger(s.logger.Handler(), slog.LevelError),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	s.logger.Info("starting server", "addr", srv.Addr, "env", s.config.Env, "version", s.config.Version)
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	s.logger.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	s.logger.Info("server stopped gracefully")
	return nil
}
