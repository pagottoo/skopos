// Package web embeds the built frontend.
package web

import "embed"

// Dist holds the frontend build output under the "dist" directory.
//
//go:embed all:dist
var Dist embed.FS
