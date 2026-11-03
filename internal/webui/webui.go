// Package webui embeds the built frontend, so that a single binary can serve it.
//
// The build copies front/dist here before compiling (see build.sh). Without it, only
// the placeholder is embedded and Embedded returns nil.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Embedded returns the embedded frontend, or nil if the binary was built without one.
func Embedded() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}
