package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	apiPageSize = 40          // jeux demandés à l'API par appel
	maxPages    = 10          // 10 pages x 40 = 400 jeux gardés en mémoire
	cacheTTL    = time.Hour   // durée de vie du cache
	retryDelay  = time.Minute // pause avant de retenter après un échec
)

var baseURL = "https://api.rawg.io/api"

var httpClient = &http.Client{Timeout: 10 * time.Second}

type GamesResponse struct {
	Count   int    `json:"count"`
	Next    string `json:"next"`
	Results []Game `json:"results"`
}

// fetchPage appelle GET /games avec uniquement page et page_size :
// aucun paramètre de recherche ou de filtre de l'API n'est utilisé.
func fetchPage(page int) (*GamesResponse, error) {
	endpoint := fmt.Sprintf("%s/games?key=%s&page=%d&page_size=%d",
		baseURL, url.QueryEscape(apiKey), page, apiPageSize)

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		// L'erreur de Go contient l'URL complète, donc la clé API :
		// on ne garde que la cause pour ne jamais l'écrire dans les logs.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("API injoignable : %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("clé API refusée (code %d)", resp.StatusCode)
	case http.StatusTooManyRequests:
		return nil, errors.New("quota de l'API dépassé (code 429)")
	default:
		return nil, fmt.Errorf("l'API a répondu avec le code %d", resp.StatusCode)
	}

	var data GamesResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("réponse illisible : %w", err)
	}
	return &data, nil
}

// fetchGames récupère plusieurs pages et les assemble dans une seule liste.
func fetchGames() ([]Game, error) {
	var all []Game
	seen := map[int]bool{}

	for page := 1; page <= maxPages; page++ {
		data, err := fetchPage(page)
		if err != nil {
			if page == 1 {
				return nil, err
			}
			log.Printf("api : page %d ignorée : %v", page, err)
			break
		}
		for _, g := range data.Results {
			if !seen[g.ID] {
				seen[g.ID] = true
				all = append(all, g)
			}
		}
		if data.Next == "" {
			break
		}
	}

	if len(all) == 0 {
		return nil, errors.New("l'API n'a renvoyé aucun jeu")
	}
	return all, nil
}

var gamesCache struct {
	mu        sync.Mutex
	games     []Game
	fetchedAt time.Time
	failedAt  time.Time
}

// GetAllGames renvoie la collection en mémoire. Elle n'appelle l'API que si le
// cache est vide ou périmé. Si l'API tombe, l'ancien cache continue d'être servi.
func GetAllGames() ([]Game, error) {
	c := &gamesCache
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.games) > 0 && time.Since(c.fetchedAt) < cacheTTL {
		return c.games, nil
	}

	// Échec récent : on n'insiste pas à chaque requête de visiteur.
	if !c.failedAt.IsZero() && time.Since(c.failedAt) < retryDelay {
		if len(c.games) > 0 {
			return c.games, nil
		}
		return nil, errors.New("API indisponible (nouvelle tentative bientôt)")
	}

	games, err := fetchGames()
	if err != nil {
		c.failedAt = time.Now()
		if len(c.games) > 0 {
			log.Println("api : échec de rafraîchissement, ancien cache conservé :", err)
			return c.games, nil
		}
		return nil, err
	}

	c.games, c.fetchedAt, c.failedAt = games, time.Now(), time.Time{}
	return c.games, nil
}

// GetGameByID récupère les informations détaillées d'un jeu depuis RAWG.

func GetGameByID(id int) (Game, error) {
	if id <= 0 {
		return Game{}, errors.New("identifiant de jeu invalide")
	}

	endpoint := fmt.Sprintf("%s/games/%d?key=%s",
		baseURL, id, url.QueryEscape(apiKey))

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return Game{}, fmt.Errorf("API injoignable : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Game{}, fmt.Errorf("l'API a répondu avec le code %d", resp.StatusCode)
	}

	var game Game
	if err := json.NewDecoder(resp.Body).Decode(&game); err != nil {
		return Game{}, fmt.Errorf("réponse illisible : %w", err)
	}

	return game, nil
}
