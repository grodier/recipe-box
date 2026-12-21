// Package account holds what the stores and the server share about
// accounts: one person's login, with a name and one or more sign-in methods.
package account

import (
	"errors"
	"strings"
)

// An Account's ID is internal: pages never show it. A form can carry it, to
// say which members were ticked.
type Account struct {
	ID   string
	Name string
}

var (
	ErrNotFound       = errors.New("account not found")
	ErrDuplicateEmail = errors.New("duplicate email")
	// ErrWrongEmailOrPassword covers an unknown email too, so a log-in
	// doesn't say which was wrong.
	ErrWrongEmailOrPassword = errors.New("wrong email or password")
)

// EmailSubject gives the only form of an address the database accepts as an
// email sign-in method's subject, so the same address in any letter case is
// one method.
func EmailSubject(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
