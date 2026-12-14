// Package main provides the startpoint to execute the application.
package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/kataras/blocks"

	"github.com/marciojalber/marciojalber.com/assets"
	"github.com/marciojalber/marciojalber.com/audit"
)

var (
	views = blocks.New("./views/html")
	mux   *http.ServeMux
)

// Main function.
func main() {
	initViewerAndMux()
	prepareAssets()
	defineRoutes()
	startServer()
}

// Initializes the viewer.
func initViewerAndMux() {
	if err := views.Load(); err != nil {
		log.Fatal(err)
	}

	isProd := os.Getenv("APP_ENV") == "prod"
	views.Reload(!isProd)

	/*
		for name := range views.TemplateNames() {
			log.Println("Template:", name)
		}

		for name := range views.LayoutNames() {
			log.Println("Layout:", name)
		}
	*/

	mux = http.NewServeMux()
}

// Prepares the assets.
func prepareAssets() {
	assetsFS, err := fs.Sub(assets.Files, "assets")
	if err != nil {
		audit.Error("%s", err.Error())
	}

	mux.Handle("GET /assets/", http.StripPrefix(
		"/assets/",
		http.FileServer(http.FS(assetsFS)),
	))
}

// Middleware function.
func defineRoutes() {
	mux.HandleFunc("/", pageHome)
	mux.HandleFunc("/email/test", serviceSendEmailTest)
}

// Middleware function.
func startServer() {
	port := "8080"
	server := &http.Server{
		Addr: ":" + port,
		Handler: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				audit.Info("%s %s", r.Method, r.URL.Path)
				next.ServeHTTP(w, r)
			})
		}(mux),
	}

	audit.Info("Server running on http://localhost:%s", port)
	err := server.ListenAndServe()
	if err != nil {
		audit.Error("%s", err.Error())
	}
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

// https://bulma.io/documentation/
// https://devicon.dev/
// https://lucide.dev/icons/
