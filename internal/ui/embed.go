// Package ui embeds the page templates.
package ui

import "embed"

//go:embed templates/*.html
var Templates embed.FS
