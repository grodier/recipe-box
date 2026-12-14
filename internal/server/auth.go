package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/validator"
)

const sessionAccountID = "accountID"

const maxFormBytes = 64 << 10

type contextKey string

const accountContextKey = contextKey("account")

func currentAccount(r *http.Request) (account.Account, bool) {
	a, ok := r.Context().Value(accountContextKey).(account.Account)
	return a, ok
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := s.sessions.GetString(r.Context(), sessionAccountID)
		if id == "" {
			next.ServeHTTP(w, r)
			return
		}
		a, err := s.accounts.Get(r.Context(), id)
		if errors.Is(err, account.ErrNotFound) {
			s.sessions.Remove(r.Context(), sessionAccountID)
			next.ServeHTTP(w, r)
			return
		}
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), accountContextKey, a)))
	})
}

func (s *Server) requireAccount(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentAccount(r); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func parseForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	return r.ParseForm()
}

func formError(w http.ResponseWriter, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		http.Error(w, "That form was too large.", http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
}

func (s *Server) logIn(r *http.Request, accountID string) error {
	if err := s.sessions.RenewToken(r.Context()); err != nil {
		return err
	}
	s.sessions.Put(r.Context(), sessionAccountID, accountID)
	return nil
}

type signupForm struct {
	Name, Email, Password string
	validator.Validator
}

type signupPage struct {
	Form           signupForm
	DuplicateEmail bool
}

func (s *Server) signupHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := currentAccount(r); ok {
		http.Redirect(w, r, personalSpacePath, http.StatusSeeOther)
		return
	}
	s.render(w, r, http.StatusOK, "signup.html", signupPage{})
}

func (s *Server) signupFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	form := signupForm{
		Name:     strings.TrimSpace(r.PostForm.Get("name")),
		Email:    strings.TrimSpace(r.PostForm.Get("email")),
		Password: r.PostForm.Get("password"),
	}
	if ok, retryAfter := s.signupLimiter.AllowWithRetry(s.ipKey(r)); !ok {
		form.AddNonFieldError(tooManyAttempts(w, retryAfter))
		s.render(w, r, http.StatusTooManyRequests, "signup.html", signupPage{Form: form})
		return
	}
	form.CheckNewAccount(form.Name, form.Email, form.Password)
	if _, badEmail := form.FieldErrors["email"]; !badEmail && !s.signupEmails[account.EmailSubject(form.Email)] {
		s.render(w, r, http.StatusForbidden, "invite_only.html", nil)
		return
	}
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "signup.html", signupPage{Form: form})
		return
	}

	id, err := s.accounts.CreateWithPassword(r.Context(), form.Name, form.Email, form.Password)
	if errors.Is(err, account.ErrDuplicateEmail) {
		form.AddFieldError("email", "There's already an account with this email.")
		s.render(w, r, http.StatusUnprocessableEntity, "signup.html", signupPage{Form: form, DuplicateEmail: true})
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.logIn(r, id); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, personalSpacePath, http.StatusSeeOther)
}

type loginForm struct {
	Email, Password string
	validator.Validator
}

type loginPage struct {
	Form loginForm
}

func (s *Server) loginHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := currentAccount(r); ok {
		http.Redirect(w, r, personalSpacePath, http.StatusSeeOther)
		return
	}
	s.render(w, r, http.StatusOK, "login.html", loginPage{})
}

func (s *Server) loginFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	form := loginForm{
		Email:    strings.TrimSpace(r.PostForm.Get("email")),
		Password: r.PostForm.Get("password"),
	}
	if ok, retryAfter := s.loginLimiter.AllowWithRetry(s.ipKey(r)); !ok {
		form.AddNonFieldError(tooManyAttempts(w, retryAfter))
		s.render(w, r, http.StatusTooManyRequests, "login.html", loginPage{Form: form})
		return
	}
	form.CheckField(validator.NotBlank(form.Email), "email", "Email is required")
	form.CheckField(validator.NotBlank(form.Password), "password", "Password is required")
	form.CheckField(validator.MaxChars(form.Password, 256), "password", "Password is too long")
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "login.html", loginPage{Form: form})
		return
	}

	// Why: failures are counted per email to slow password guessing against
	// one account from many addresses. The hit is taken before Authenticate,
	// so concurrent attempts can't all slip past the limit, and given back
	// unless the email or password was wrong.
	emailKey := account.EmailSubject(form.Email)
	if ok, retryAfter := s.loginFailureLimiter.AllowWithRetry(emailKey); !ok {
		form.AddNonFieldError(tooManyAttempts(w, retryAfter))
		s.render(w, r, http.StatusTooManyRequests, "login.html", loginPage{Form: form})
		return
	}
	a, err := s.accounts.Authenticate(r.Context(), form.Email, form.Password)
	if !errors.Is(err, account.ErrWrongEmailOrPassword) {
		s.loginFailureLimiter.Refund(emailKey)
	}
	if errors.Is(err, account.ErrWrongEmailOrPassword) {
		form.AddNonFieldError("Email or password is wrong")
		s.render(w, r, http.StatusUnprocessableEntity, "login.html", loginPage{Form: form})
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.logIn(r, a.ID); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, personalSpacePath, http.StatusSeeOther)
}

func (s *Server) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if err := s.sessions.Destroy(r.Context()); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
