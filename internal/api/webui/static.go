//go:build !weirweb

package webui

import (
	"embed"
	"io/fs"
)

//go:embed placeholder/index.html
var embedded embed.FS

// Assets is the committed fallback page. Vite never writes this directory.
func Assets() fs.FS {
	sub, err := fs.Sub(embedded, "placeholder")
	if err != nil {
		return embedded
	}
	return sub
}
