package main

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"performance-lab-api/internal/platform"
)

type paymentRequest struct {
	OrderID       string  `json:"order_id"`
	UserID        string  `json:"user_id"`
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", platform.HealthHandler("payment-service"))
	mux.HandleFunc("/payments/authorize", authorize)
	mux.HandleFunc("/payments/capture", capture)

	platform.StartServer("payment-service", platform.Env("PORT", ":8084"), mux)
}

func authorize(w http.ResponseWriter, r *http.Request) {
	handlePayment(w, r, "authorized")
}

func capture(w http.ResponseWriter, r *http.Request) {
	handlePayment(w, r, "captured")
}

func handlePayment(w http.ResponseWriter, r *http.Request, status string) {
	if !platform.RequireMethod(w, r, http.MethodPost) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "PAYMENT_DELAY_MS")

	var request paymentRequest
	if err := platform.ReadJSON(r, &request); err != nil {
		http.Error(w, "invalid payment request", http.StatusBadRequest)
		return
	}
	if request.UserID == "" || request.OrderID == "" || request.Amount <= 0 {
		http.Error(w, "user_id, order_id, and positive amount are required", http.StatusBadRequest)
		return
	}

	hash := sha1.Sum([]byte(fmt.Sprintf("%s:%s:%f:%s", request.OrderID, request.UserID, request.Amount, status)))
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"payment_id": hex.EncodeToString(hash[:])[:16],
		"status":     status,
		"amount":     request.Amount,
		"created_at": time.Now().UTC(),
	})
}
