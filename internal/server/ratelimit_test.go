package server

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/account"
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
	b := newBrowserWith(t, Config{Env: "development", ProxyHops: 1}, browserOptions{})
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
	b := newBrowserWith(t, Config{Env: "development", SignupEmails: email, ProxyHops: 1}, browserOptions{})
	b.postFrom(ip(100), "/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}}).wantAt(t, "/spaces/self/recipes")
	b.post("/logout", nil).wantAt(t, "/login")

	for i := range 11 {
		if p := b.postFrom(ip(100+i), "/login", url.Values{"email": {email}, "password": {pw}}); p.status != http.StatusOK || p.path != "/spaces/self/recipes" {
			t.Fatalf("successful log-in %d = %d at %s, want 200 at /spaces/self/recipes", i+1, p.status, p.path)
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
	b := newBrowserWith(t, Config{Env: "development", ProxyHops: 1}, browserOptions{})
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

type blockingAccounts struct {
	AccountStore
	calls   atomic.Int32
	release chan struct{}
}

func (s *blockingAccounts) Authenticate(ctx context.Context, email, password string) (account.Account, error) {
	s.calls.Add(1)
	<-s.release
	return s.AccountStore.Authenticate(ctx, email, password)
}

func TestFailedLogInLimitHoldsForConcurrentAttempts(t *testing.T) {
	blocking := &blockingAccounts{release: make(chan struct{})}
	b := newBrowserWith(t, Config{Env: "development", ProxyHops: 1}, browserOptions{
		accounts: func(a AccountStore) AccountStore { blocking.AccountStore = a; return blocking },
	})

	codes := make(chan int, 20)
	form := url.Values{"email": {"nobody@example.com"}, "password": {"wrong horse battery"}}.Encode()
	for i := range 20 {
		go func() {
			req, err := http.NewRequest(http.MethodPost, b.srv.URL+"/login", strings.NewReader(form))
			if err != nil {
				codes <- 0
				return
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("X-Forwarded-For", ip(i+1))
			resp, err := b.client.Do(req)
			if err != nil {
				codes <- 0
				return
			}
			resp.Body.Close()
			codes <- resp.StatusCode
		}()
	}

	timeout := time.After(10 * time.Second)
	for i := range 10 {
		select {
		case code := <-codes:
			if code != http.StatusTooManyRequests {
				t.Errorf("response %d while 10 attempts wait on the password check = %d, want 429", i+1, code)
			}
		case <-timeout:
			close(blocking.release)
			t.Fatalf("got %d of 10 refusals before the password checks finished", i)
		}
	}
	close(blocking.release)
	for i := range 10 {
		if code := <-codes; code != http.StatusUnprocessableEntity {
			t.Errorf("released attempt %d = %d, want 422", i+1, code)
		}
	}
	if n := blocking.calls.Load(); n != 10 {
		t.Errorf("passwords checked %d times, want 10", n)
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestNonPublicClientIPWarnsOnce(t *testing.T) {
	const warning = "client IP from X-Forwarded-For is not a public address"
	var logs syncBuffer
	b := newBrowserWith(t, Config{Env: "development", ProxyHops: 1}, browserOptions{logs: &logs})
	form := url.Values{"email": {"nobody@example.com"}, "password": {pw}}

	b.postFrom(ip(1), "/login", form)
	if strings.Contains(logs.String(), warning) {
		t.Fatalf("warned about a public address; log:\n%s", logs.String())
	}

	b.postFrom("10.0.0.5", "/login", form)
	b.postFrom("10.0.0.6", "/login", form)
	if n := strings.Count(logs.String(), warning); n != 1 {
		t.Fatalf("%d warnings, want 1; log:\n%s", n, logs.String())
	}
	if !strings.Contains(logs.String(), "ip=10.0.0.5") || !strings.Contains(logs.String(), "proxy_hops=1") {
		t.Errorf("warning doesn't name the address and hops; log:\n%s", logs.String())
	}
}
