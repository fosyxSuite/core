// Package web bevat de gebundelde frontend (web/dist, gemaakt door het platform met esbuild).
package web

import "embed"

// FS bevat dist/app.js en dist/app.css.
//
//go:embed dist
var FS embed.FS
