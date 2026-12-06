package web

import "embed"

// FS embeds all static assets (CSS, JS) and HTML templates into the single Go binary.
//
//go:embed static templates
var FS embed.FS
