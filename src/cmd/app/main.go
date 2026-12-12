// Package main provides the startpoint to execute the application.
package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"

	"github.com/marciojalber/marciojalber.com/assets"
	"github.com/marciojalber/marciojalber.com/audit"
)

// Main function.
func main() {
	mux := http.NewServeMux()

	assetsFS, err := fs.Sub(assets.Files, "assets")
	if err != nil {
		audit.Error(err.Error())
	}

	mux.Handle("GET /assets/", http.StripPrefix(
		"/assets/",
		http.FileServer(http.FS(assetsFS)),
	))

	mux.HandleFunc("/", pageHome)

	server := &http.Server{
		Addr:    ":8080",
		Handler: middleware(mux),
	}

	audit.Info("Server running on http://localhost:8080")
	err = server.ListenAndServe()
	if err != nil {
		audit.Error(err.Error())
	}
}

// Middleware function.
func middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		audit.Info("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// Respond for requests "/" and "/app/home".
func pageHome(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	fname := "views/html/pages/app/home.html"
	content, err := os.ReadFile(fname)
	if err != nil {
		audit.Error("Page template [%s] not found.", fname)
	}

	fmt.Fprintf(w, string(content), name)
}
