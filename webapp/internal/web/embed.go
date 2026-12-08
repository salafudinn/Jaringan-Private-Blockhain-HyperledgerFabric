package web

import "embed"

// DistFS embeds the compiled React + Vite + Tailwind frontend from dist/.
//
//go:embed all:dist
var DistFS embed.FS
