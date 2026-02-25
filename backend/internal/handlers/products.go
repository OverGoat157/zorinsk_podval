package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"hozshop/internal/models"
	"hozshop/internal/services"
)

// ProductsHandler handles GET /api/products and GET /api/products/:id.
type ProductsHandler struct {
	sabyClient  *services.SabyClient
	cache       *services.Cache
	productsTTL time.Duration
	stockTTL    time.Duration
}

// NewProductsHandler creates a new ProductsHandler.
func NewProductsHandler(
	sabyClient *services.SabyClient,
	cache *services.Cache,
	productsTTL,
	stockTTL time.Duration,
) *ProductsHandler {
	return &ProductsHandler{
		sabyClient:  sabyClient,
		cache:       cache,
		productsTTL: productsTTL,
		stockTTL:    stockTTL,
	}
}

const cacheKeyAllProducts = "products:all"

// List handles GET /api/products with optional filters:
// ?category=, ?search=, ?in_stock=true, ?min_price=, ?max_price=, ?page=, ?per_page=
func (h *ProductsHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	categoryFilter := q.Get("category")
	searchFilter := strings.ToLower(strings.TrimSpace(q.Get("search")))
	inStockOnly := q.Get("in_stock") == "true"
	minPrice, _ := strconv.ParseFloat(q.Get("min_price"), 64)
	maxPrice, _ := strconv.ParseFloat(q.Get("max_price"), 64)

	// Try fresh cache first
	allProducts, stale := h.loadProducts(w)
	if allProducts == nil {
		return
	}

	// Apply client-side filters on the full product list
	filtered := filterProducts(allProducts, categoryFilter, searchFilter, inStockOnly, minPrice, maxPrice)

	// Paginate
	total := len(filtered)
	start := (page - 1) * perPage
	if start > total {
		start = total
	}
	end := start + perPage
	if end > total {
		end = total
	}

	resp := models.ProductsResponse{
		Items:   filtered[start:end],
		Total:   total,
		Page:    page,
		PerPage: perPage,
		Stale:   stale,
	}

	jsonResponse(w, resp)
}

// Get handles GET /api/products/{id}.
func (h *ProductsHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/products/")
	id = strings.TrimSuffix(id, "/")
	if id == "" {
		jsonError(w, "product id is required", http.StatusBadRequest)
		return
	}

	// Check per-product cache
	cacheKey := "product:" + id
	if cached, ok := h.cache.Get(cacheKey); ok {
		jsonResponse(w, cached)
		return
	}

	// Look up in full products cache
	if allCached, ok := h.cache.Get(cacheKeyAllProducts); ok {
		for _, p := range allCached.([]models.Product) {
			if p.ID == id {
				h.cache.Set(cacheKey, p, h.productsTTL)
				jsonResponse(w, p)
				return
			}
		}
	}

	jsonError(w, "product not found", http.StatusNotFound)
}

// loadProducts returns the full product list, fetching from СБИС if needed.
// Returns (nil, false) and writes an error response if both live fetch and stale cache fail.
func (h *ProductsHandler) loadProducts(w http.ResponseWriter) (products []models.Product, stale bool) {
	if cached, ok := h.cache.Get(cacheKeyAllProducts); ok {
		return cached.([]models.Product), false
	}

	// Fetch live data from СБИС
	fresh, _, err := h.sabyClient.GetProducts(1, 1000)
	if err != nil {
		// Fall back to stale cache
		if staleCached, ok := h.cache.Get(cacheKeyAllProducts + ":stale"); ok {
			return staleCached.([]models.Product), true
		}
		jsonError(w, "failed to fetch products", http.StatusServiceUnavailable)
		return nil, false
	}

	// Enrich with live stock data
	ids := make([]string, len(fresh))
	for i, p := range fresh {
		ids[i] = p.ID
	}
	if stocks, stockErr := h.sabyClient.GetStocks(ids); stockErr == nil {
		for i, p := range fresh {
			if qty, ok := stocks[p.ID]; ok {
				fresh[i].Stock = qty
				fresh[i].InStock = qty > 0
			}
		}
	}

	// Cache fresh data plus a long-lived stale copy
	h.cache.Set(cacheKeyAllProducts, fresh, h.productsTTL)
	h.cache.Set(cacheKeyAllProducts+":stale", fresh, h.productsTTL*24*time.Hour/time.Second)

	return fresh, false
}

// filterProducts applies in-memory filters on a product slice.
func filterProducts(products []models.Product, category, search string, inStockOnly bool, minPrice, maxPrice float64) []models.Product {
	result := make([]models.Product, 0, len(products))
	for _, p := range products {
		if category != "" && p.CategoryID != category {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(p.Name), search) {
			continue
		}
		if inStockOnly && !p.InStock {
			continue
		}
		if minPrice > 0 && p.Price < minPrice {
			continue
		}
		if maxPrice > 0 && p.Price > maxPrice {
			continue
		}
		result = append(result, p)
	}
	return result
}
