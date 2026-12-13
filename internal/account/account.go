// Package account holds what the stores and the server share about
// accounts: one person's login, with a name and one or more sign-in methods.
package account

import (
	"errors"
	"strings"
)

// An Account's ID is internal: pages never show it.
type Account struct {
	ID   string
	Name string
}

var (
	// ErrNotFound: no account has the ID.
	ErrNotFound = errors.New("account not found")
	// ErrDuplicateEmail: an account already signs in with the email.
	ErrDuplicateEmail = errors.New("duplicate email")
	// ErrWrongEmailOrPassword covers an unknown email too, so a log-in
	// doesn't say which was wrong.
	ErrWrongEmailOrPassword = errors.New("wrong email or password")
)

// EmailSubject is an email sign-in method's subject: the address trimmed
// and lowercased, as the database requires.
func EmailSubject(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
