// Package web holds the files the UI server embeds: templates and static assets.
package web

import "embed"

//go:embed templates static
var FS embed.FS
