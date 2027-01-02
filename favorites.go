package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const favoritesFile = "data/favorites.json"

var favoritesMu sync.Mutex

// readFavoritesLocked lit les favoris.
// Cette fonction doit être appelée avec le verrou déjà activé.
func readFavoritesLocked() ([]Game, error) {
	data, err := os.ReadFile(favoritesFile)
	if errors.Is(err, os.ErrNotExist) {
		return []Game{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lecture des favoris : %w", err)
	}

	var games []Game
	if err := json.Unmarshal(data, &games); err != nil {
		return nil, fmt.Errorf("fichier des favoris illisible : %w", err)
	}

	if games == nil {
		games = []Game{}
	}
	return games, nil
}

// writeFavoritesLocked enregistre les favoris dans le fichier JSON.
func writeFavoritesLocked(games []Game) error {
	if err := os.MkdirAll(filepath.Dir(favoritesFile), 0755); err != nil {
		return fmt.Errorf("création du dossier des favoris : %w", err)
	}

	data, err := json.MarshalIndent(games, "", "  ")
	if err != nil {
		return fmt.Errorf("conversion des favoris en JSON : %w", err)
	}

	if err := os.WriteFile(favoritesFile, data, 0644); err != nil {
		return fmt.Errorf("enregistrement des favoris : %w", err)
	}
	return nil
}

// getFavorites renvoie la liste enregistrée.
func getFavorites() ([]Game, error) {
	favoritesMu.Lock()
	defer favoritesMu.Unlock()

	return readFavoritesLocked()
}

// favoriteIDs construit une carte permettant de savoir rapidement
// si un jeu est déjà dans les favoris.
func favoriteIDs(games []Game) map[int]bool {
	ids := make(map[int]bool, len(games))
	for _, game := range games {
		ids[game.ID] = true
	}
	return ids
}

type FavoritesPageData struct {
	Games []Game
	Total int
}

// favoritesHandler affiche la page des favoris.
func favoritesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		renderError(w, http.StatusMethodNotAllowed, "Méthode non autorisée.")
		return
	}

	games, err := getFavorites()
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Impossible de lire les favoris.")
		return
	}

	render(w, "favorites.html", FavoritesPageData{
		Games: games,
		Total: len(games),
	})
}

// safeReturnPath évite de rediriger le visiteur vers un site extérieur.
func safeReturnPath(path string) string {
	if strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") {
		return path
	}
	return "/favorites"
}

// favoriteAddHandler ajoute un jeu aux favoris.
func favoriteAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed, "Méthode non autorisée.")
		return
	}

	if err := r.ParseForm(); err != nil {
		renderError(w, http.StatusBadRequest, "Formulaire invalide.")
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id <= 0 {
		renderError(w, http.StatusBadRequest, "Identifiant de jeu invalide.")
		return
	}

	// On récupère les informations du jeu depuis RAWG.
	game, err := GetGameByID(id)
	if err != nil {
		renderError(w, http.StatusBadGateway, "Impossible de récupérer ce jeu depuis l'API.")
		return
	}

	if game.ID == 0 {
		renderError(w, http.StatusNotFound, "Jeu introuvable.")
		return
	}

	favoritesMu.Lock()
	defer favoritesMu.Unlock()

	games, err := readFavoritesLocked()
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Impossible de lire les favoris.")
		return
	}

	// Ne pas enregistrer deux fois le même jeu.
	for _, existing := range games {
		if existing.ID == game.ID {
			http.Redirect(w, r, safeReturnPath(r.FormValue("return")), http.StatusSeeOther)
			return
		}
	}

	games = append(games, game)

	if err := writeFavoritesLocked(games); err != nil {
		renderError(w, http.StatusInternalServerError, "Impossible d'enregistrer le favori.")
		return
	}

	http.Redirect(w, r, safeReturnPath(r.FormValue("return")), http.StatusSeeOther)
}

// favoriteRemoveHandler retire un jeu des favoris.
func favoriteRemoveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed, "Méthode non autorisée.")
		return
	}

	if err := r.ParseForm(); err != nil {
		renderError(w, http.StatusBadRequest, "Formulaire invalide.")
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id <= 0 {
		renderError(w, http.StatusBadRequest, "Identifiant de jeu invalide.")
		return
	}

	favoritesMu.Lock()
	defer favoritesMu.Unlock()

	games, err := readFavoritesLocked()
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Impossible de lire les favoris.")
		return
	}

	filtered := make([]Game, 0, len(games))
	for _, game := range games {
		if game.ID != id {
			filtered = append(filtered, game)
		}
	}

	if err := writeFavoritesLocked(filtered); err != nil {
		renderError(w, http.StatusInternalServerError, "Impossible de mettre à jour les favoris.")
		return
	}

	http.Redirect(w, r, safeReturnPath(r.FormValue("return")), http.StatusSeeOther)
}
