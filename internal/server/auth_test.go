package server

import (
	"context"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/linkpage"
	"github.com/grodier/recipe-box/internal/psql"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
)

type browser struct {
	t      *testing.T
	srv    *httptest.Server
	client *http.Client
}

func newBrowser(t *testing.T, signupEmails string) *browser {
	t.Helper()
	return newBrowserWith(t, Config{Env: "development", SignupEmails: signupEmails}, browserOptions{})
}

type browserOptions struct {
	logs     io.Writer
	accounts func(AccountStore) AccountStore
	recipes  func(RecipeStore) RecipeStore
	cooks    func(CookStore) CookStore
	now      func() time.Time
	readPage func(context.Context, string) (linkpage.Details, error)
}

// Why: /test/visit starts a session for a visitor who isn't logged in, so a
// test can see log-in replace that session's token.
func newBrowserWith(t *testing.T, cfg Config, opts browserOptions) *browser {
	t.Helper()
	migrated(t)
	db := psqltest.NewDB(t)
	sm := NewSessionManager(db, "development")
	var accounts AccountStore = &psql.AccountStore{DB: db}
	if opts.accounts != nil {
		accounts = opts.accounts(accounts)
	}
	var recipes RecipeStore = &psql.RecipeStore{DB: db}
	if opts.recipes != nil {
		recipes = opts.recipes(recipes)
	}
	var cooks CookStore = &psql.CookStore{DB: db}
	if opts.cooks != nil {
		cooks = opts.cooks(cooks)
	}
	logs := opts.logs
	if logs == nil {
		logs = io.Discard
	}
	s := New(cfg, slog.New(slog.NewTextHandler(logs, nil)), sm, Stores{Accounts: accounts, Spaces: &psql.SpaceStore{DB: db}, Recipes: recipes, Cooks: cooks})
	if opts.now != nil {
		s.now = opts.now
	}
	if opts.readPage != nil {
		s.readPage = opts.readPage
	}
	r := s.Handler().(*chi.Mux)
	r.Get("/test/visit", func(w http.ResponseWriter, r *http.Request) { sm.Put(r.Context(), "visited", true) })
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &browser{t: t, srv: srv, client: &http.Client{Jar: jar}}
}

func signedUpWith(t *testing.T, opts browserOptions) *browser {
	t.Helper()
	email := newEmail(t)
	b := newBrowserWith(t, Config{Env: "development", SignupEmails: email}, opts)
	b.post("/signup", url.Values{"name": {"George"}, "email": {email}, "password": {pw}}).wantAt(t, "/recipes")
	return b
}

type page struct {
	status       int
	path         string
	raw          string
	body         string
	cacheControl string
	retryAfter   string
}

func (b *browser) do(req *http.Request) page {
	b.t.Helper()
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return page{status: resp.StatusCode, path: resp.Request.URL.Path, raw: string(body), body: html.UnescapeString(string(body)),
		cacheControl: resp.Header.Get("Cache-Control"), retryAfter: resp.Header.Get("Retry-After")}
}

func (b *browser) get(path string) page {
	b.t.Helper()
	req, err := http.NewRequest(http.MethodGet, b.srv.URL+path, nil)
	if err != nil {
		b.t.Fatal(err)
	}
	return b.do(req)
}

func (b *browser) post(path string, form url.Values) page {
	b.t.Helper()
	return b.postFrom("", path, form)
}

// Why: ip is sent as X-Forwarded-For, which the server reads only when its
// Config.ProxyHops is 1; empty sends none.
func (b *browser) postFrom(ip, path string, form url.Values) page {
	b.t.Helper()
	req, err := http.NewRequest(http.MethodPost, b.srv.URL+path, strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if ip != "" {
		req.Header.Set("X-Forwarded-For", ip)
	}
	return b.do(req)
}

func (b *browser) unfollowed(method, path string, form url.Values) (status int, location string) {
	b.t.Helper()
	req, err := http.NewRequest(method, b.srv.URL+path, strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	client := *b.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode, resp.Header.Get("Location")
}

func (b *browser) sessionCookie() string {
	u, _ := url.Parse(b.srv.URL)
	for _, c := range b.client.Jar.Cookies(u) {
		if c.Name == "session" {
			return c.Value
		}
	}
	return ""
}

func newEmail(t *testing.T) string {
	t.Helper()
	email := fmt.Sprintf("cook-%d@example.com", psqltest.Unique())
	t.Cleanup(func() {
		_, err := psqltest.NewDB(t).Exec(`DELETE FROM accounts WHERE id IN
			(SELECT account_id FROM sign_in_methods WHERE kind = 'email' AND subject = $1)`, email)
		if err != nil {
			t.Errorf("delete account: %v", err)
		}
	})
	return email
}

func (p page) wantAt(t *testing.T, path string) {
	t.Helper()
	if p.status != http.StatusOK || p.path != path {
		t.Fatalf("landed on %s with %d, want %s with 200:\n%s", p.path, p.status, path, p.body)
	}
}

func (p page) wantText(t *testing.T, text string) {
	t.Helper()
	if !strings.Contains(p.body, text) {
		t.Errorf("%s doesn't say %q:\n%s", p.path, text, p.body)
	}
}

const pw = "correct horse battery"

func TestSignUpLogOutLogIn(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)

	b.get("/test/visit")
	before := b.sessionCookie()
	if before == "" {
		t.Fatal("/test/visit set no session cookie")
	}

	home := b.post("/signup", url.Values{"name": {"Ada Lovelace"}, "email": {email}, "password": {pw}})
	home.wantAt(t, "/recipes")
	home.wantAccount(t, "Ada Lovelace")
	if after := b.sessionCookie(); after == "" || after == before {
		t.Errorf("session token after sign-up = %q, want a new one (before: %q)", after, before)
	}
	loggedIn := b.sessionCookie()

	b.post("/logout", nil).wantAt(t, "/login")
	b.get("/").wantAt(t, "/login")

	stale := newBrowser(t, "")
	u, _ := url.Parse(stale.srv.URL)
	stale.client.Jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: loggedIn}})
	stale.get("/").wantAt(t, "/login")

	b.get("/test/visit")
	loggedOut := b.sessionCookie()
	home = b.post("/login", url.Values{"email": {" " + strings.ToUpper(email) + " "}, "password": {pw}})
	home.wantAt(t, "/recipes")
	home.wantAccount(t, "Ada Lovelace")
	if after := b.sessionCookie(); after == "" || after == loggedOut || after == loggedIn {
		t.Errorf("session token after log-in = %q, want a new one (before: %q)", after, loggedOut)
	}
}

func TestLogInWrong(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}}).wantAt(t, "/recipes")
	b.post("/logout", nil).wantAt(t, "/login")

	for name, form := range map[string]url.Values{
		"wrong password": {"email": {email}, "password": {"wrong horse battery"}},
		"unknown email":  {"email": {"nobody-" + email}, "password": {pw}},
	} {
		t.Run(name, func(t *testing.T) {
			p := b.post("/login", form)
			if p.status != http.StatusUnprocessableEntity || p.path != "/login" {
				t.Errorf("POST /login = %d at %s, want 422 at /login", p.status, p.path)
			}
			p.wantText(t, "Email or password is wrong")
			p.wantText(t, `value="`+form.Get("email")+`"`)
			b.get("/").wantAt(t, "/login")
		})
	}
}

func TestSignUpDuplicateEmail(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}}).wantAt(t, "/recipes")

	other := newBrowser(t, email)
	p := other.post("/signup", url.Values{"name": {"Grace"}, "email": {strings.ToUpper(email)}, "password": {"another horse battery"}})
	if p.status != http.StatusUnprocessableEntity {
		t.Errorf("second sign-up = %d, want 422", p.status)
	}
	text, links := p.element(t, "email-error")
	if want := "There's already an account with this email."; !strings.Contains(text, want) {
		t.Errorf("email error = %q, want it to say %q", text, want)
	}
	if !slices.Contains(links, "/login") {
		t.Errorf("email error links to %v, want /login", links)
	}
	other.get("/").wantAt(t, "/login")
}

func TestSignUpInvalid(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	p := b.post("/signup", url.Values{"name": {"  "}, "email": {email}, "password": {email}})
	if p.status != http.StatusUnprocessableEntity {
		t.Errorf("POST /signup = %d, want 422", p.status)
	}
	p.wantText(t, "Name is required")
	p.wantText(t, "Your password can't be your email address.")
	p.wantText(t, `value="`+email+`"`)
	b.get("/").wantAt(t, "/login")
}

func TestSignUpPasswordHint(t *testing.T) {
	const hint = "At least 8 characters."
	email := newEmail(t)
	b := newBrowser(t, email)
	b.get("/signup").wantText(t, hint)

	tests := map[string]struct{ password, want string }{
		"short": {"short", "Password is too short " + hint},
		"blank": {"", "Password is required " + hint},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p := b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {tt.password}})
			if p.status != http.StatusUnprocessableEntity {
				t.Errorf("POST /signup = %d, want 422", p.status)
			}
			if got := p.fieldError(t, "password"); got != tt.want {
				t.Errorf("password describedby text = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoggedOutPages(t *testing.T) {
	b := newBrowser(t, "")
	b.get("/").wantAt(t, "/login")

	login := b.get("/login")
	login.wantAt(t, "/login")
	login.wantText(t, `href="/signup"`)

	signup := b.get("/signup")
	signup.wantAt(t, "/signup")
	signup.wantText(t, `href="/login"`)
}

func TestDeletedAccountLogsOut(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	home := b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}})
	home.wantAt(t, "/recipes")
	if cc := home.cacheControl; cc != "no-store" {
		t.Errorf("home Cache-Control = %q, want no-store", cc)
	}

	if _, err := psqltest.NewDB(t).Exec(`DELETE FROM accounts WHERE id IN
		(SELECT account_id FROM sign_in_methods WHERE kind = 'email' AND subject = $1)`, email); err != nil {
		t.Fatal(err)
	}
	b.get("/").wantAt(t, "/login")
}

func TestLoggedInSkipsLogInAndSignUp(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}}).wantAt(t, "/recipes")
	b.get("/login").wantAt(t, "/recipes")
	b.get("/signup").wantAt(t, "/recipes")
}

func TestCrossSiteFormRefused(t *testing.T) {
	b := newBrowser(t, "")
	for _, path := range []string{"/signup", "/login", "/logout"} {
		req, err := http.NewRequest(http.MethodPost, b.srv.URL+path, strings.NewReader("email=a%40example.com"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		if p := b.do(req); p.status != http.StatusForbidden {
			t.Errorf("cross-site POST %s = %d, want 403", path, p.status)
		}
	}
}

func TestSignUpListIgnoresCaseAndSpaces(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, "someone@example.com, "+strings.ToUpper(email)+" ,")
	home := b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}})
	home.wantAt(t, "/recipes")
	home.wantAccount(t, "Ada")
}

func TestSignUpRefused(t *testing.T) {
	for name, list := range map[string]string{
		"email not on the list": "someone@example.com",
		"empty list":            "",
		"list of blanks":        " , ",
	} {
		t.Run(name, func(t *testing.T) {
			email := newEmail(t)
			b := newBrowser(t, list)
			p := b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}})
			if p.status != http.StatusForbidden || p.path != "/signup" {
				t.Errorf("POST /signup = %d at %s, want 403 at /signup", p.status, p.path)
			}
			text, links := p.element(t, "invite-only")
			if want := "Recipe box is invite-only. To join, ask someone who already uses it to send you an invite link."; !strings.Contains(text, want) {
				t.Errorf("page says %q, want %q", text, want)
			}
			if !slices.Contains(links, "/login") {
				t.Errorf("page links to %v, want /login", links)
			}
			b.get("/").wantAt(t, "/login")

			var n int
			if err := psqltest.NewDB(t).QueryRow(`SELECT count(*) FROM sign_in_methods WHERE kind = 'email' AND subject = $1`, email).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Errorf("%d accounts with %s, want none", n, email)
			}
		})
	}
}

func TestSignUpMalformedEmailNotOnList(t *testing.T) {
	b := newBrowser(t, "")
	p := b.post("/signup", url.Values{"name": {"Ada"}, "email": {"not-an-email"}, "password": {pw}})
	if p.status != http.StatusUnprocessableEntity {
		t.Errorf("POST /signup = %d, want 422", p.status)
	}
	p.wantText(t, "Email must be a valid email address")
}
