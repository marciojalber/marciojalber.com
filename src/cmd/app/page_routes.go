package main

import (
	"net/http"

	"github.com/marciojalber/marciojalber.com/config"
)

// Respond for requests "/" and "/app/home".
func pageHome(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"appName":   config.AppName,
		"pageTitle": "Home",
	}
	renderPage(w, "main", "app/home/view", data)
}
