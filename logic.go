package main

import (
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// ---------- Recherche et filtres (faits à la main, sans paramètres de l'API) ----------

type Filters struct {
	Query     string  // recherche texte
	Platform  string  // filtre 1
	Genre     string  // filtre 2
	Year      string  // filtre 3
	MinRating float64 // filtre 4 (note minimale)
}

// ParseFilters lit l'URL et ignore les valeurs invalides au lieu de planter.
func ParseFilters(v url.Values) Filters {
	f := Filters{
		Query:    cleanText(v.Get("q")),
		Platform: cleanText(v.Get("platform")),
		Genre:    cleanText(v.Get("genre")),
	}
	if y := strings.TrimSpace(v.Get("year")); len(y) == 4 {
		if _, err := strconv.Atoi(y); err == nil {
			f.Year = y
		}
	}
	if r := strings.TrimSpace(v.Get("min_rating")); r != "" {
		if x, err := strconv.ParseFloat(r, 64); err == nil && x > 0 && x <= 5 {
			f.MinRating = x
		}
	}
	return f
}

func cleanText(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > 100 {
		s = string(r[:100])
	}
	return s
}

// Values reconstruit les paramètres d'URL (pour garder les filtres dans les liens).
func (f Filters) Values() url.Values {
	v := url.Values{}
	if f.Query != "" {
		v.Set("q", f.Query)
	}
	if f.Platform != "" {
		v.Set("platform", f.Platform)
	}
	if f.Genre != "" {
		v.Set("genre", f.Genre)
	}
	if f.Year != "" {
		v.Set("year", f.Year)
	}
	if f.MinRating > 0 {
		v.Set("min_rating", strconv.FormatFloat(f.MinRating, 'f', -1, 64))
	}
	return v
}

// matchesQuery : la recherche porte sur le nom, les genres, les tags et les plateformes.
func matchesQuery(g Game, query string) bool {
	q := strings.ToLower(query)
	if strings.Contains(strings.ToLower(g.Name), q) {
		return true
	}
	for _, genre := range g.Genres {
		if strings.Contains(strings.ToLower(genre.Name), q) {
			return true
		}
	}
	for _, tag := range g.Tags {
		if strings.Contains(strings.ToLower(tag.Name), q) {
			return true
		}
	}
	for _, p := range g.Platforms {
		if strings.Contains(strings.ToLower(p.Platform.Name), q) {
			return true
		}
	}
	return false
}

// Match applique tous les critères actifs : ils se cumulent (ET logique).
func (f Filters) Match(g Game) bool {
	if f.Query != "" && !matchesQuery(g, f.Query) {
		return false
	}
	if f.Platform != "" && !g.HasPlatform(f.Platform) {
		return false
	}
	if f.Genre != "" && !g.HasGenre(f.Genre) {
		return false
	}
	if f.Year != "" && g.Year() != f.Year {
		return false
	}
	if f.MinRating > 0 && g.Rating < f.MinRating {
		return false
	}
	return true
}

// FilterGames parcourt la collection et ne garde que les jeux qui correspondent.
func FilterGames(games []Game, f Filters) []Game {
	result := make([]Game, 0, len(games))
	for _, g := range games {
		if f.Match(g) {
			result = append(result, g)
		}
	}
	return result
}

// ---------- Valeurs proposées dans les listes déroulantes ----------

func AvailablePlatforms(games []Game) []string {
	set := map[string]bool{}
	for _, g := range games {
		for _, p := range g.Platforms {
			if p.Platform.Name != "" {
				set[p.Platform.Name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(set))
}

func AvailableGenres(games []Game) []string {
	set := map[string]bool{}
	for _, g := range games {
		for _, genre := range g.Genres {
			if genre.Name != "" {
				set[genre.Name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(set))
}

// AvailableYears renvoie les années présentes, de la plus récente à la plus ancienne.
func AvailableYears(games []Game) []string {
	set := map[string]bool{}
	for _, g := range games {
		if y := g.Year(); y != "" {
			set[y] = true
		}
	}
	years := slices.Sorted(maps.Keys(set))
	slices.Reverse(years)
	return years
}

// ---------- Pagination (faite à la main) ----------

var PerPageChoices = []int{10, 20, 30}

const DefaultPerPage = 20

// ParsePerPage n'accepte que 10, 20 ou 30 ; sinon valeur par défaut.
func ParsePerPage(s string) int {
	if n, err := strconv.Atoi(s); err == nil && slices.Contains(PerPageChoices, n) {
		return n
	}
	return DefaultPerPage
}

func ParsePage(s string) int {
	if n, err := strconv.Atoi(s); err == nil && n >= 1 {
		return n
	}
	return 1
}

type Pagination struct {
	Page       int
	PerPage    int
	TotalItems int
	TotalPages int
}

// Paginate découpe la liste (déjà filtrée) et renvoie la tranche de la page demandée.
// Une page trop grande est ramenée à la dernière page.
func Paginate[T any](items []T, page, perPage int) ([]T, Pagination) {
	total := len(items)
	pages := (total + perPage - 1) / perPage
	if pages == 0 {
		pages = 1
	}
	page = max(1, min(page, pages))

	start := (page - 1) * perPage
	end := min(start+perPage, total)

	return items[start:end], Pagination{
		Page:       page,
		PerPage:    perPage,
		TotalItems: total,
		TotalPages: pages,
	}
}
