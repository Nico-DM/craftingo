package main

import "net/http"

func (cfg *apiConfig) handleHelp(w http.ResponseWriter, r *http.Request) {
	cfg.render(w, r, "help.html", map[string]any{"Title": "How crafting works"})
}
