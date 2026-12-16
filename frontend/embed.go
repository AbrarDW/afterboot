// Package frontend holds the built Vue interface. Run build.ps1 to create it.
package frontend

import "embed"

//go:embed all:dist
var Files embed.FS
