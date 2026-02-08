package api

import (
	"sync"
	"time"

	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

// Cache gère le stockage temporaire en mémoire des résultats de l'API GitHub
type Cache struct {
	mu  sync.RWMutex
	prs map[string]cacheEntry
}

type cacheEntry struct {
	prs     []types.PullRequest
	filters []types.Filter
	expires time.Time
}

// NewCache initialise un nouveau cache et lance le nettoyage automatique
func NewCache() *Cache {
	c := &Cache{
		prs: make(map[string]cacheEntry),
	}
	go c.startCleanupTimer()
	return c
}

// GetPRs tente de récupérer les PRs depuis le cache si elles sont valides et correspondent aux filtres
func (c *Cache) GetPRs(repo string, filters []types.Filter) ([]types.PullRequest, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.prs[repo]
	if !exists {
		return nil, false
	}

	// Vérification de l'expiration
	if time.Now().After(entry.expires) {
		return nil, false
	}

	// Vérification si les filtres sont identiques
	if !filtersEqual(entry.filters, filters) {
		return nil, false
	}

	return entry.prs, true
}

// SetPRs enregistre les PRs dans le cache pour une durée de 5 minutes
func (c *Cache) SetPRs(repo string, filters []types.Filter, prs []types.PullRequest) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.prs[repo] = cacheEntry{
		prs:     prs,
		filters: filters,
		expires: time.Now().Add(5 * time.Minute),
	}
}

// startCleanupTimer supprime périodiquement les entrées expirées pour libérer la mémoire
func (c *Cache) startCleanupTimer() {
	ticker := time.NewTicker(10 * time.Minute)
	for range ticker.C {
		c.mu.Lock()
		for repo, entry := range c.prs {
			if time.Now().After(entry.expires) {
				delete(c.prs, repo)
			}
		}
		c.mu.Unlock()
	}
}

// filtersEqual compare deux listes de filtres de manière stricte
func filtersEqual(a, b []types.Filter) bool {
	if len(a) != len(b) {
		return false
	}

	// Création d'un map pour comparer les filtres indépendamment de l'ordre
	// On concatène Key+Operator+Value pour créer une signature unique par filtre
	mapA := make(map[string]bool)
	for _, f := range a {
		sig := f.Key + string(f.Operator) + f.Value
		mapA[sig] = true
	}

	for _, f := range b {
		sig := f.Key + string(f.Operator) + f.Value
		if !mapA[sig] {
			return false
		}
	}

	return true
}