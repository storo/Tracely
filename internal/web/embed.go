package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:static
var staticFiles embed.FS

// StaticFS returns a filesystem with the embedded static files.
// The files are expected to be in web/out/ after running `npm run build`.
func StaticFS() fs.FS {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		// Fall back to empty if static files not present
		return staticFiles
	}
	return sub
}

// SPAHandler creates an HTTP handler that serves static files
// with SPA (Single Page Application) routing support.
// For any path that doesn't match a static file, it serves index.html.
func SPAHandler() http.Handler {
	staticFS := StaticFS()
	fileServer := http.FileServer(http.FS(staticFS))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Clean the path
		urlPath := path.Clean(r.URL.Path)
		if urlPath == "/" {
			urlPath = "/index.html"
		}

		// Remove leading slash for fs.Open
		fsPath := strings.TrimPrefix(urlPath, "/")

		// Try to open the file
		f, err := staticFS.Open(fsPath)
		if err != nil {
			// Check if it's a directory and try index.html
			if strings.HasSuffix(urlPath, "/") || !strings.Contains(path.Base(urlPath), ".") {
				indexPath := path.Join(fsPath, "index.html")
				if _, err := staticFS.Open(indexPath); err == nil {
					r.URL.Path = "/" + indexPath
					fileServer.ServeHTTP(w, r)
					return
				}
			}

			// Serve index.html for SPA routing
			r.URL.Path = "/index.html"
			fileServer.ServeHTTP(w, r)
			return
		}
		f.Close()

		// Serve the actual file
		r.URL.Path = urlPath
		fileServer.ServeHTTP(w, r)
	})
}

// HasStaticFiles returns true if the embedded static files are available.
func HasStaticFiles() bool {
	f, err := staticFiles.Open("static/index.html")
	if err != nil {
		return false
	}
	f.Close()
	return true
}
