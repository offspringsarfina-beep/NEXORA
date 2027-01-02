package main

import (
	"log"
	"net/http"
	"strconv"
)

type DetailPageData struct {
	Game       Game
	IsFavorite bool
}

func gameDetailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		renderError(w, http.StatusMethodNotAllowed, "Méthode non autorisée.")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		renderError(w, http.StatusNotFound, "Jeu introuvable.")
		return
	}

	game, err := GetGameByID(id)
	if err != nil {
		log.Println("api : impossible de récupérer le jeu :", err)
		renderError(w, http.StatusBadGateway, "Impossible de récupérer les détails du jeu.")
		return
	}

	if game.ID == 0 {
		renderError(w, http.StatusNotFound, "Jeu introuvable.")
		return
	}

	favorites, err := getFavorites()
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Impossible de lire les favoris.")
		return
	}

	render(w, "detail.html", DetailPageData{
		Game:       game,
		IsFavorite: favoriteIDs(favorites)[game.ID],
	})
}
