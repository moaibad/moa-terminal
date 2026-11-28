// Package ui embeds the built frontend (ui/dist) into moa.exe.
package ui

import "embed"

//go:embed all:dist
var Assets embed.FS
