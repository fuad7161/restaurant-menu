// Package web embeds the HTML templates and static files into the binary.
package web

import "embed"

//go:embed templates/*.html
var Templates embed.FS

//go:embed static
var Static embed.FS

// Blog holds the article bodies, one HTML file per article and language:
// blog/<lang>/<slug>.html for en, bn, hi and ar (listed in internal/server/blog.go).
//
//go:embed blog
var Blog embed.FS
