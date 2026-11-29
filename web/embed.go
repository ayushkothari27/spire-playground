// Package web embeds the built frontend (web/dist) into the Go binary,
// so the Control Room ships as a single file.
package web

import (
	"embed"
	"io/fs"
)

// dist holds the output of `npm run build`. The directory always contains a
// .gitkeep so the Go build works even before the frontend has been built.
//
//go:embed all:dist
var dist embed.FS

// Assets returns the built frontend with the "dist/" prefix removed.
func Assets() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		// Only possible if the embed directive above is changed incorrectly.
		panic(err)
	}
	return sub
}
