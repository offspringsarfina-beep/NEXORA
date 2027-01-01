package main

import (
	"log"
	"net/http"
)

type HomePageData struct {
	Total    int
	Featured []Game
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		renderError(w, http.StatusMethodNotAllowed, "Méthode non autorisée.")
		return
	}

	all, err := GetAllGames()
	if err != nil {
		log.Println("api :", err)
		renderError(w, http.StatusServiceUnavailable, "Le service de jeux est indisponible, réessaie plus tard.")
		return
	}

	featured := all
	if len(featured) > 6 {
		featured = featured[:6]
	}

	data := HomePageData{
		Total:    len(all),
		Featured: featured,
	}

	render(w, "home.html", data)
}
