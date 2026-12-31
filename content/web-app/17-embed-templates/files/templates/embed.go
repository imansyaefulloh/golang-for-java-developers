// Package templates has the HTML of all pages.
package templates

import "embed"

// Files has the templates, which are a part of the program.
//
//go:embed *.html
var Files embed.FS
