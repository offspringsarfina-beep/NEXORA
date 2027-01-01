package main

import "strings"

// NamedItem correspond à un objet {id, name, slug} de l'API (genre, tag, plateforme).
type NamedItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// PlatformEntry : dans la liste des jeux, chaque plateforme est enveloppée
// dans un objet {"platform": {...}}.
type PlatformEntry struct {
	Platform NamedItem `json:"platform"`
}

// Game est un jeu tel que renvoyé par l'endpoint /games.
type Game struct {
	ID              int             `json:"id"`
	Slug            string          `json:"slug"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	DescriptionRaw  string          `json:"description_raw"`
	Website         string          `json:"website"`
	Released        string          `json:"released"`
	BackgroundImage string          `json:"background_image"`
	Rating          float64         `json:"rating"`
	Metacritic      int             `json:"metacritic"`
	Platforms       []PlatformEntry `json:"platforms"`
	Genres          []NamedItem     `json:"genres"`
	Tags            []NamedItem     `json:"tags"`
}

// Year renvoie l'année de sortie ("2015-05-19" -> "2015"), ou "" si inconnue.
func (g Game) Year() string {
	if len(g.Released) >= 4 {
		return g.Released[:4]
	}
	return ""
}

func (g Game) HasPlatform(name string) bool {
	for _, p := range g.Platforms {
		if strings.EqualFold(p.Platform.Name, name) {
			return true
		}
	}
	return false
}

func (g Game) HasGenre(name string) bool {
	for _, genre := range g.Genres {
		if strings.EqualFold(genre.Name, name) {
			return true
		}
	}
	return false
}
