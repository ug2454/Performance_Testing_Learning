package main

import (
	"net/http"
	"strings"

	"performance-lab-api/internal/platform"
)

type product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Popularity  int     `json:"popularity"`
	Description string  `json:"description"`
}

var products = []product{
	{ID: "SKU-001", Name: "Wireless Keyboard", Category: "electronics", Price: 49.99, Popularity: 98, Description: "Compact keyboard for daily work"},
	{ID: "SKU-002", Name: "Noise Cancelling Headphones", Category: "electronics", Price: 129.99, Popularity: 95, Description: "Over-ear headphones for focused work"},
	{ID: "SKU-003", Name: "Standing Desk Mat", Category: "office", Price: 39.99, Popularity: 87, Description: "Anti-fatigue mat for long standing sessions"},
	{ID: "SKU-004", Name: "USB-C Dock", Category: "electronics", Price: 89.99, Popularity: 92, Description: "Docking station with HDMI and ethernet"},
	{ID: "SKU-005", Name: "Notebook Pack", Category: "office", Price: 14.99, Popularity: 73, Description: "Three-pack of ruled notebooks"},
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", platform.HealthHandler("catalog-service"))
	mux.HandleFunc("/products/", getProduct)
	mux.HandleFunc("/products", listProducts)
	mux.HandleFunc("/search", searchProducts)
	mux.HandleFunc("/recommendations", recommendations)

	platform.StartServer("catalog-service", platform.Env("PORT", ":8082"), mux)
}

func listProducts(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "CATALOG_DELAY_MS")
	platform.WriteJSON(w, http.StatusOK, products)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "CATALOG_DETAIL_DELAY_MS")

	id := strings.TrimPrefix(r.URL.Path, "/products/")
	for _, current := range products {
		if current.ID == id {
			platform.WriteJSON(w, http.StatusOK, current)
			return
		}
	}

	http.Error(w, "product not found", http.StatusNotFound)
}

func searchProducts(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "CATALOG_SEARCH_DELAY_MS")

	query := strings.ToLower(r.URL.Query().Get("q"))
	result := make([]product, 0)
	for _, current := range products {
		matchesName := strings.Contains(strings.ToLower(current.Name), query)
		matchesCategory := strings.Contains(strings.ToLower(current.Category), query)
		if query == "" || matchesName || matchesCategory {
			result = append(result, current)
		}
	}

	platform.WriteJSON(w, http.StatusOK, result)
}

func recommendations(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "CATALOG_RECOMMENDATION_DELAY_MS")

	limit := platform.EnvInt("RECOMMENDATION_LIMIT", 3)
	if limit > len(products) {
		limit = len(products)
	}

	platform.WriteJSON(w, http.StatusOK, products[:limit])
}
