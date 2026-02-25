package handlers

import (
	"net/http"
	"time"

	"hozshop/internal/models"
	"hozshop/internal/services"
)

// CategoriesHandler handles GET /api/categories.
type CategoriesHandler struct {
	sabyClient *services.SabyClient
	cache      *services.Cache
	ttl        time.Duration
}

// NewCategoriesHandler creates a new CategoriesHandler.
func NewCategoriesHandler(sabyClient *services.SabyClient, cache *services.Cache, ttl time.Duration) *CategoriesHandler {
	return &CategoriesHandler{sabyClient: sabyClient, cache: cache, ttl: ttl}
}

// List handles GET /api/categories and returns the category tree.
func (h *CategoriesHandler) List(w http.ResponseWriter, r *http.Request) {
	const cacheKey = "categories"

	if cached, ok := h.cache.Get(cacheKey); ok {
		jsonResponse(w, cached)
		return
	}

	categories, err := h.sabyClient.GetCategories()
	if err != nil {
		// Fall back to stale cache
		if stale, ok := h.cache.Get(cacheKey + ":stale"); ok {
			w.Header().Set("X-Data-Stale", "true")
			jsonResponse(w, stale)
			return
		}
		jsonError(w, "failed to fetch categories", http.StatusServiceUnavailable)
		return
	}

	h.cache.Set(cacheKey, categories, h.ttl)
	h.cache.Set(cacheKey+":stale", categories, 24*time.Hour)

	jsonResponse(w, categories)
}

// staticCategories returns a hardcoded fallback category tree used in demo mode.
func staticCategories() []models.Category {
	return []models.Category{
		{ID: "cleaning", Name: "Средства для уборки", Children: []models.Category{
			{ID: "detergents", Name: "Моющие средства", ParentID: "cleaning"},
			{ID: "mops", Name: "Швабры и вёдра", ParentID: "cleaning"},
		}},
		{ID: "tools", Name: "Инструменты", Children: []models.Category{
			{ID: "hand-tools", Name: "Ручной инструмент", ParentID: "tools"},
			{ID: "power-tools", Name: "Электроинструмент", ParentID: "tools"},
		}},
		{ID: "garden", Name: "Сад и огород"},
		{ID: "hardware", Name: "Скобяные изделия"},
	}
}
