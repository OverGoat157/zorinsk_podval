package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/lesismal/nbio/nbhttp"

	"hozshop/config"
	"hozshop/internal/handlers"
	"hozshop/internal/middleware"
	"hozshop/internal/services"
)

func main() {
	// Load configuration from .env / environment
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialise shared services
	cache := services.NewCache()
	sabyClient := services.NewSabyClient(cfg.SabyAPIURL, cfg.SabyLogin, cfg.SabyPassword, cfg.MockMode)

	productsTTL := time.Duration(cfg.CacheTTLProducts) * time.Second
	stockTTL := time.Duration(cfg.CacheTTLStock) * time.Second

	// Initialise handlers
	productsHandler := handlers.NewProductsHandler(sabyClient, cache, productsTTL, stockTTL)
	categoriesHandler := handlers.NewCategoriesHandler(sabyClient, cache, productsTTL)
	ordersHandler := handlers.NewOrdersHandler(sabyClient)
	webhookHandler := handlers.NewWebhookHandler(cache)

	// Build router
	mux := http.NewServeMux()

	// Products
	mux.HandleFunc("/api/products", productsHandler.List)
	mux.HandleFunc("/api/products/", productsHandler.Get)

	// Categories
	mux.HandleFunc("/api/categories", categoriesHandler.List)

	// Orders
	mux.HandleFunc("/api/orders", ordersHandler.Create)

	// СБИС webhook
	mux.HandleFunc("/api/webhook/saby", webhookHandler.HandleSaby)

	// Health check
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"status":"ok"}`)
	})

	// Wrap with middleware (applied in reverse — logger is outermost)
	handler := middleware.CORS(cfg.CORSOrigin)(mux)
	handler = middleware.Logger(handler)

	// Create high-performance NBIO engine
	// NPoller = NumCPU*2 to saturate all CPU cores with I/O workers
	engine := nbhttp.NewEngine(nbhttp.Config{
		Network:        "tcp",
		Addrs:          []string{":" + cfg.ServerPort},
		NPoller:        runtime.NumCPU() * 2,
		ReadBufferSize: 4096,
		MaxLoad:        1000000,
	})
	engine.Handler = handler

	if err := engine.Start(); err != nil {
		log.Fatalf("Failed to start NBIO engine: %v", err)
	}

	log.Printf("Server listening on :%s (NBIO, %d pollers)", cfg.ServerPort, runtime.NumCPU()*2)

	// Graceful shutdown on SIGINT / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	engine.Stop()
	log.Println("Server stopped.")
}
