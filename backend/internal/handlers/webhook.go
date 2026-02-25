package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"hozshop/internal/services"
)

// WebhookHandler handles POST /api/webhook/saby for stock update notifications from СБИС.
type WebhookHandler struct {
	cache *services.Cache
}

// NewWebhookHandler creates a new WebhookHandler.
func NewWebhookHandler(cache *services.Cache) *WebhookHandler {
	return &WebhookHandler{cache: cache}
}

// sabyWebhookPayload represents a generic СБИС webhook payload.
type sabyWebhookPayload struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

// HandleSaby handles POST /api/webhook/saby.
// On any stock-related event it invalidates the products and stock cache keys,
// forcing the next request to pull fresh data from СБИС.
func (h *WebhookHandler) HandleSaby(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload sabyWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		// Non-fatal: accept any payload, just log it
		log.Printf("Webhook: failed to parse payload: %v", err)
	}
	defer r.Body.Close()

	log.Printf("Webhook: received СБИС event '%s' — invalidating stock cache", payload.Event)

	// Invalidate cached product data so the next request fetches fresh stock levels
	h.cache.InvalidatePrefix("products:")
	h.cache.InvalidatePrefix("product:")

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true}`))
}
