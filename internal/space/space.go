// Package space holds what the stores and the server share about spaces: the
// people and records that share one set of recipes and one calendar.
package space

import "errors"

type Kind string

const (
	Personal Kind = "personal"
	Shared   Kind = "shared"
)

// PersonalName is how the personal space is shown. It can't be renamed.
const PersonalName = "Personal"

// A Space's ID is internal: pages never show it.
type Space struct {
	ID   string
	Kind Kind
	Name string
}

var ErrNotFound = errors.New("space not found")
