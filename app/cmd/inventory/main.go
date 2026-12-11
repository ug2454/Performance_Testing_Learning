package main

import (
	"net/http"
	"strings"
	"sync"

	"performance-lab-api/internal/platform"
)

type stockItem struct {
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
	Warehouse string `json:"warehouse"`
}

type stockRequest struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

var (
	mu    sync.Mutex
	stock = map[string]stockItem{
		"SKU-001": {SKU: "SKU-001", Quantity: 120, Warehouse: "blr-1"},
		"SKU-002": {SKU: "SKU-002", Quantity: 80, Warehouse: "blr-1"},
		"SKU-003": {SKU: "SKU-003", Quantity: 200, Warehouse: "mum-1"},
		"SKU-004": {SKU: "SKU-004", Quantity: 50, Warehouse: "hyd-1"},
		"SKU-005": {SKU: "SKU-005", Quantity: 300, Warehouse: "mum-1"},
	}
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", platform.HealthHandler("inventory-service"))
	mux.HandleFunc("/inventory/", getStock)
	mux.HandleFunc("/inventory", listStock)
	mux.HandleFunc("/inventory/reserve", reserveStock)
	mux.HandleFunc("/inventory/release", releaseStock)

	platform.StartServer("inventory-service", platform.Env("PORT", ":8083"), mux)
}

func listStock(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "INVENTORY_READ_DELAY_MS")

	mu.Lock()
	defer mu.Unlock()

	result := make([]stockItem, 0, len(stock))
	for _, current := range stock {
		result = append(result, current)
	}
	platform.WriteJSON(w, http.StatusOK, result)
}

func getStock(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "INVENTORY_READ_DELAY_MS")

	sku := strings.TrimPrefix(r.URL.Path, "/inventory/")
	mu.Lock()
	current, ok := stock[sku]
	mu.Unlock()
	if !ok {
		http.Error(w, "stock item not found", http.StatusNotFound)
		return
	}

	platform.WriteJSON(w, http.StatusOK, current)
}

func reserveStock(w http.ResponseWriter, r *http.Request) {
	updateStock(w, r, -1, "reserved")
}

func releaseStock(w http.ResponseWriter, r *http.Request) {
	updateStock(w, r, 1, "released")
}

func updateStock(w http.ResponseWriter, r *http.Request, direction int, action string) {
	if !platform.RequireMethod(w, r, http.MethodPost) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "INVENTORY_WRITE_DELAY_MS")

	var request stockRequest
	if err := platform.ReadJSON(r, &request); err != nil {
		http.Error(w, "invalid stock request", http.StatusBadRequest)
		return
	}
	if request.SKU == "" || request.Quantity <= 0 {
		http.Error(w, "sku and positive quantity are required", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	current, ok := stock[request.SKU]
	if !ok {
		http.Error(w, "stock item not found", http.StatusNotFound)
		return
	}
	if direction < 0 && current.Quantity < request.Quantity {
		http.Error(w, "insufficient stock", http.StatusConflict)
		return
	}

	current.Quantity += direction * request.Quantity
	stock[request.SKU] = current

	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"action": action,
		"stock":  current,
	})
}
