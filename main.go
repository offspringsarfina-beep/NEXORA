package main

import (
	"log"
	"net/http"
	"os"
)

var apiKey string

func main() {
	apiKey = os.Getenv("RAWG_API_KEY")
	if apiKey == "" {
		log.Fatal("La variable d'environnement RAWG_API_KEY est vide")
	}

	go func() {
		if _, err := GetAllGames(); err != nil {
			log.Println("api : préchargement impossible :", err)
		}
	}()

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/games", gamesHandler)
	mux.HandleFunc("/search", gamesHandler)
	mux.HandleFunc("/games/{id}", gameDetailHandler)

	mux.HandleFunc("/favorites", favoritesHandler)
	mux.HandleFunc("/favorites/add", favoriteAddHandler)
	mux.HandleFunc("/favorites/remove", favoriteRemoveHandler)

	log.Println("Serveur lancé sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
