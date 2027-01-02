package main

import (
	"log"
	"net/http"
	"strconv"
)

type PageLink struct {
	Label   string
	URL     string
	Current bool
	Gap     bool // vrai = affiche "…"
}

type ActiveFilter struct {
	Label     string
	RemoveURL string
}

type GamesPageData struct {
	Title          string
	Action         string
	Games          []Game
	Total          int
	AllCount       int
	F              Filters
	PerPage        int
	PerPageChoices []int
	RatingChoices  []float64
	Platforms      []string
	Genres         []string
	Years          []string
	Active         []ActiveFilter
	ResetURL       string
	PageLinks      []PageLink
	PrevURL        string
	NextURL        string
	Pagination     Pagination
	FavoriteIDs    map[int]bool
}

// pageURL construit un lien qui conserve recherche, filtres et nombre par page.
func pageURL(path string, f Filters, perPage, page int) string {
	v := f.Values()
	if perPage != DefaultPerPage {
		v.Set("per_page", strconv.Itoa(perPage))
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return path
	}
	return path + "?" + v.Encode()
}

func buildPageLinks(p Pagination, link func(int) string) []PageLink {
	var links []PageLink
	last := 0
	for i := 1; i <= p.TotalPages; i++ {
		if i == 1 || i == p.TotalPages || (i >= p.Page-2 && i <= p.Page+2) {
			if last != 0 && i-last > 1 {
				links = append(links, PageLink{Gap: true})
			}
			links = append(links, PageLink{Label: strconv.Itoa(i), URL: link(i), Current: i == p.Page})
			last = i
		}
	}
	return links
}

// activeFilters fabrique les pastilles "x" qui retirent un filtre à la fois.
func activeFilters(path string, f Filters, perPage int) []ActiveFilter {
	var out []ActiveFilter
	add := func(label string, without Filters) {
		out = append(out, ActiveFilter{Label: label, RemoveURL: pageURL(path, without, perPage, 1)})
	}
	if f.Query != "" {
		w := f
		w.Query = ""
		add("Recherche : "+f.Query, w)
	}
	if f.Platform != "" {
		w := f
		w.Platform = ""
		add("Plateforme : "+f.Platform, w)
	}
	if f.Genre != "" {
		w := f
		w.Genre = ""
		add("Genre : "+f.Genre, w)
	}
	if f.Year != "" {
		w := f
		w.Year = ""
		add("Année : "+f.Year, w)
	}
	if f.MinRating > 0 {
		w := f
		w.MinRating = 0
		add("Note ≥ "+strconv.FormatFloat(f.MinRating, 'f', -1, 64), w)
	}
	return out
}

// gamesHandler sert /games (collection) et /search (résultats de recherche).
func gamesHandler(w http.ResponseWriter, r *http.Request) {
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

	q := r.URL.Query()
	f := ParseFilters(q)
	perPage := ParsePerPage(q.Get("per_page"))
	page := ParsePage(q.Get("page"))
	path := r.URL.Path

	filtered := FilterGames(all, f)
	pageGames, pg := Paginate(filtered, page, perPage)

	title := "Tous les jeux"
	if path == "/search" {
		title = "Rechercher un jeu"
		if f.Query != "" {
			title = "Résultats pour « " + f.Query + " »"
		}
	}
	favorites, err := getFavorites()
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Impossible de lire les favoris.")
		return
	}

	data := GamesPageData{
		Title:          title,
		Action:         path,
		Games:          pageGames,
		Total:          len(filtered),
		AllCount:       len(all),
		F:              f,
		PerPage:        perPage,
		PerPageChoices: PerPageChoices,
		RatingChoices:  []float64{3, 3.5, 4, 4.5},
		Platforms:      AvailablePlatforms(all),
		Genres:         AvailableGenres(all),
		Years:          AvailableYears(all),
		Active:         activeFilters(path, f, perPage),
		ResetURL:       path,
		Pagination:     pg,
		FavoriteIDs:    favoriteIDs(favorites),
	}

	link := func(p int) string { return pageURL(path, f, perPage, p) }
	data.PageLinks = buildPageLinks(pg, link)
	if pg.Page > 1 {
		data.PrevURL = link(pg.Page - 1)
	}
	if pg.Page < pg.TotalPages {
		data.NextURL = link(pg.Page + 1)
	}

	render(w, "games.html", data)
}
