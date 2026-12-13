package server

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func (p page) wantTooMany(t *testing.T, minutes int) {
	t.Helper()
	if p.status != http.StatusTooManyRequests {
		t.Fatalf("%s = %d, want 429:\n%s", p.path, p.status, p.body)
	}
	if secs, err := strconv.Atoi(p.retryAfter); err != nil || secs <= (minutes-1)*60 || secs > minutes*60 {
		t.Errorf("Retry-After = %q, want seconds in (%d, %d]", p.retryAfter, (minutes-1)*60, minutes*60)
	}
	p.wantText(t, fmt.Sprintf("Too many attempts. Try again in %d minutes.", minutes))
}

func ip(n int) string { return fmt.Sprintf("198.51.100.%d", n) }

func TestLogInLimitPerIP(t *testing.T) {
	b := newBrowserWith(t, Config{Env: "development", ProxyHops: 1})
	for i := range 20 {
		form := url.Values{"email": {fmt.Sprintf("nobody-%d@example.com", i)}, "password": {pw}}
		if p := b.postFrom(ip(1), "/login", form); p.status != http.StatusUnprocessableEntity {
			t.Fatalf("log-in %d = %d, want 422", i+1, p.status)
		}
	}

	p := b.postFrom(ip(1), "/login", url.Values{"email": {"nobody-21@example.com"}, "password": {pw}})
	p.wantTooMany(t, 10)
	p.wantText(t, `value="nobody-21@example.com"`)

	if p := b.postFrom(ip(2), "/login", url.Values{"email": {"nobody-22@example.com"}, "password": {pw}}); p.status != http.StatusUnprocessableEntity {
		t.Errorf("log-in from another IP = %d, want 422", p.status)
	}
}

func TestFailedLogInLimitPerEmail(t *testing.T) {
	email := newEmail(t)
	b := newBrowserWith(t, Config{Env: "development", SignupEmails: email, ProxyHops: 1})
	b.postFrom(ip(100), "/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}}).wantAt(t, "/")
	b.post("/logout", nil).wantAt(t, "/login")

	for i := range 11 {
		if p := b.postFrom(ip(100+i), "/login", url.Values{"email": {email}, "password": {pw}}); p.status != http.StatusOK || p.path != "/" {
			t.Fatalf("successful log-in %d = %d at %s, want 200 at /", i+1, p.status, p.path)
		}
		b.post("/logout", nil).wantAt(t, "/login")
	}

	for i := range 10 {
		addr := email
		if i%2 == 1 {
			addr = strings.ToUpper(email)
		}
		if p := b.postFrom(ip(i+1), "/login", url.Values{"email": {addr}, "password": {"wrong horse battery"}}); p.status != http.StatusUnprocessableEntity {
			t.Fatalf("failed log-in %d = %d, want 422", i+1, p.status)
		}
	}

	b.postFrom(ip(11), "/login", url.Values{"email": {email}, "password": {"wrong horse battery"}}).wantTooMany(t, 15)
	b.postFrom(ip(12), "/login", url.Values{"email": {email}, "password": {pw}}).wantTooMany(t, 15)
	b.get("/").wantAt(t, "/login")

	if p := b.postFrom(ip(13), "/login", url.Values{"email": {"other-" + email}, "password": {pw}}); p.status != http.StatusUnprocessableEntity {
		t.Errorf("log-in with another email = %d, want 422", p.status)
	}
}

func TestSignUpLimitPerIP(t *testing.T) {
	b := newBrowserWith(t, Config{Env: "development", ProxyHops: 1})
	form := url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "password": {pw}}
	for i := range 10 {
		if p := b.postFrom(ip(1), "/signup", form); p.status != http.StatusForbidden {
			t.Fatalf("sign-up %d = %d, want 403", i+1, p.status)
		}
	}

	p := b.postFrom(ip(1), "/signup", form)
	p.wantTooMany(t, 60)
	p.wantText(t, `value="ada@example.com"`)

	if p := b.postFrom(ip(2), "/signup", form); p.status != http.StatusForbidden {
		t.Errorf("sign-up from another IP = %d, want 403", p.status)
	}
}

func TestLimitsIgnoreForwardedForWithoutProxyHops(t *testing.T) {
	b := newBrowser(t, "")
	form := url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "password": {pw}}
	for i := range 10 {
		b.postFrom(ip(i+1), "/signup", form)
	}
	b.postFrom(ip(11), "/signup", form).wantTooMany(t, 60)
}
