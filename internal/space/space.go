// Package space holds what the stores and the server share about spaces: the
// people and records that share one set of recipes and one calendar.
package space

import "errors"

type Kind string

const (
	Personal Kind = "personal"
	Shared   Kind = "shared"
)

const (
	// PersonalName is how the personal space is shown. It can't be renamed.
	PersonalName = "Personal"
	// PersonalKey names the personal space in addresses. Only its owner sees
	// it, so "self" always means the reader's own.
	PersonalKey = "self"
)

// A Space's ID is internal: pages never show it.
type Space struct {
	ID string
	// Key names the space in its pages' addresses, /spaces/<Key>: "self"
	// for the personal space, the space's TID for a shared one.
	Key  string
	Kind Kind
	Name string
	// Default is true for the reader's default space: where new things go
	// when a form doesn't start on another space.
	Default bool
}

var (
	ErrNotFound = errors.New("space not found")
	// ErrDuplicateTID means a shared space already has the TID being saved.
	ErrDuplicateTID = errors.New("duplicate space TID")
)
