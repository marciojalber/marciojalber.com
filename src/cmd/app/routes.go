package main

import "net/http"

// Respond for requests "/" and "/app/home".
func pageHome(w http.ResponseWriter, r *http.Request) {
	// name := r.URL.Query().Get("name")
	data := map[string]any{
		"appName":   "My CV",
		"pageTitle": "Home",
	}
	renderPage(w, "main", "app/home/view", data)
}
