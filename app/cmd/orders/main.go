package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"performance-lab-api/internal/platform"
)

type orderItemRequest struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

type createOrderRequest struct {
	UserID        string             `json:"user_id"`
	Items         []orderItemRequest `json:"items"`
	PaymentMethod string             `json:"payment_method"`
}

type productResponse struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type order struct {
	ID        string             `json:"id"`
	UserID    string             `json:"user_id"`
	Items     []orderItemRequest `json:"items"`
	Total     float64            `json:"total"`
	Status    string             `json:"status"`
	Payment   map[string]any     `json:"payment"`
	CreatedAt time.Time          `json:"created_at"`
	Links     map[string]string  `json:"links"`
}

var (
	client       = platform.HTTPClient()
	identityURL  = platform.Env("IDENTITY_URL", "http://localhost:8081")
	catalogURL   = platform.Env("CATALOG_URL", "http://localhost:8082")
	inventoryURL = platform.Env("INVENTORY_URL", "http://localhost:8083")
	paymentURL   = platform.Env("PAYMENT_URL", "http://localhost:8084")

	mu     sync.Mutex
	orders = map[string]order{}
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", platform.HealthHandler("order-service"))
	mux.HandleFunc("/orders/", getOrder)
	mux.HandleFunc("/orders", ordersHandler)

	platform.StartServer("order-service", platform.Env("PORT", ":8085"), mux)
}

func ordersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listOrders(w, r)
	case http.MethodPost:
		createOrder(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func listOrders(w http.ResponseWriter, r *http.Request) {
	platform.DelayFromQueryOrEnv(r, "ORDER_READ_DELAY_MS")

	mu.Lock()
	defer mu.Unlock()

	result := make([]order, 0, len(orders))
	for _, current := range orders {
		result = append(result, current)
	}
	platform.WriteJSON(w, http.StatusOK, result)
}

func getOrder(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "ORDER_READ_DELAY_MS")

	id := strings.TrimPrefix(r.URL.Path, "/orders/")
	mu.Lock()
	current, ok := orders[id]
	mu.Unlock()
	if !ok {
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}

	platform.WriteJSON(w, http.StatusOK, current)
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	platform.DelayFromQueryOrEnv(r, "ORDER_WRITE_DELAY_MS")

	var request createOrderRequest
	if err := platform.ReadJSON(r, &request); err != nil {
		http.Error(w, "invalid order request", http.StatusBadRequest)
		return
	}
	if request.UserID == "" || len(request.Items) == 0 {
		http.Error(w, "user_id and at least one item are required", http.StatusBadRequest)
		return
	}
	if request.PaymentMethod == "" {
		request.PaymentMethod = "card"
	}

	if err := ensureUserExists(request.UserID); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	total := 0.0
	for _, item := range request.Items {
		if item.SKU == "" || item.Quantity <= 0 {
			http.Error(w, "each item needs sku and positive quantity", http.StatusBadRequest)
			return
		}

		product, err := getProduct(item.SKU)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		total += product.Price * float64(item.Quantity)

		if err := reserveInventory(item); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
	}

	id := fmt.Sprintf("ord-%d", time.Now().UnixNano())
	payment, err := authorizePayment(id, request.UserID, total, request.PaymentMethod)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	created := order{
		ID:        id,
		UserID:    request.UserID,
		Items:     request.Items,
		Total:     total,
		Status:    "created",
		Payment:   payment,
		CreatedAt: time.Now().UTC(),
		Links: map[string]string{
			"self":      "/orders/" + id,
			"inventory": inventoryURL,
			"payment":   paymentURL,
		},
	}

	mu.Lock()
	orders[id] = created
	mu.Unlock()

	platform.WriteJSON(w, http.StatusCreated, created)
}

func ensureUserExists(userID string) error {
	resp, err := client.Get(identityURL + "/users/" + userID)
	if err != nil {
		return fmt.Errorf("identity service unavailable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("identity service rejected user %s", userID)
	}
	return nil
}

func getProduct(sku string) (productResponse, error) {
	resp, err := client.Get(catalogURL + "/products/" + sku)
	if err != nil {
		return productResponse{}, fmt.Errorf("catalog service unavailable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return productResponse{}, fmt.Errorf("catalog service rejected sku %s", sku)
	}

	var product productResponse
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return productResponse{}, fmt.Errorf("invalid catalog response: %w", err)
	}
	return product, nil
}

func reserveInventory(item orderItemRequest) error {
	return postJSON(inventoryURL+"/inventory/reserve", item, nil)
}

func authorizePayment(orderID, userID string, amount float64, method string) (map[string]any, error) {
	request := map[string]any{
		"order_id":       orderID,
		"user_id":        userID,
		"amount":         amount,
		"payment_method": method,
	}

	var response map[string]any
	if err := postJSON(paymentURL+"/payments/authorize", request, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func postJSON(url string, request any, response any) error {
	body, err := json.Marshal(request)
	if err != nil {
		return err
	}

	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("downstream service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("downstream service returned %s", resp.Status)
	}

	if response != nil {
		return json.NewDecoder(resp.Body).Decode(response)
	}
	return nil
}
