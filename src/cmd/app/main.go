// Package main provides the startpoint to execute the application.
package main

import (
	"io/fs"
	"log"
	"net/http"

	"github.com/kataras/blocks"

	"github.com/marciojalber/marciojalber.com/assets"
	"github.com/marciojalber/marciojalber.com/audit"
)

var views = blocks.New("./views/html").Reload(true)

// Main function.
func main() {
	if err := views.Load(); err != nil {
		log.Fatal(err)
	}

	/*
		for name := range views.TemplateNames() {
			log.Println("Template:", name)
		}

		for name := range views.LayoutNames() {
			log.Println("Layout:", name)
		}
	*/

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
	// name := r.URL.Query().Get("name")
	data := map[string]any{
		"appName":   "My CV",
		"pageTitle": "Home",
	}
	renderPage(w, "main", "app/home", data)
}

func renderPage(w http.ResponseWriter, layout, page string, data map[string]any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := views.ExecuteTemplate(
		w,
		"pages/"+page,
		"layouts/"+layout,
		data,
	); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", 500)
	}
}
