// Package space holds what the stores and the server share about spaces: the
// people and records that share one recipe box and calendar.
package space

import (
	"errors"

	"github.com/grodier/recipe-box/internal/account"
)

// Kind is a space's kind. Every account has exactly one Personal space.
type Kind string

const (
	Personal Kind = "personal"
	Shared   Kind = "shared"
)

const (
	// PersonalKey is the personal space's key in page addresses, as in atproto.
	PersonalKey = "self"
	// PersonalName is how the personal space is shown. It can't be renamed.
	PersonalName = "Personal"
)

// A Space's ID is internal: pages never show it.
type Space struct {
	ID      string
	Kind    Kind
	Name    string
	Members []account.Account
}

var ErrNotFound = errors.New("space not found")
