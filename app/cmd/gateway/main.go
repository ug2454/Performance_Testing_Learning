package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"performance-lab-api/internal/platform"
)

func main() {
	identityURL := platform.Env("IDENTITY_URL", "http://localhost:8081")
	catalogURL := platform.Env("CATALOG_URL", "http://localhost:8082")
	inventoryURL := platform.Env("INVENTORY_URL", "http://localhost:8083")
	paymentURL := platform.Env("PAYMENT_URL", "http://localhost:8084")
	orderURL := platform.Env("ORDER_URL", "http://localhost:8085")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", platform.HealthHandler("api-gateway"))
	mux.HandleFunc("/api/auth/", proxy(identityURL, "/api"))
	mux.HandleFunc("/api/users", proxy(identityURL, "/api"))
	mux.HandleFunc("/api/users/", proxy(identityURL, "/api"))
	mux.HandleFunc("/api/catalog/", proxy(catalogURL, "/api/catalog"))
	mux.HandleFunc("/api/inventory", proxy(inventoryURL, "/api"))
	mux.HandleFunc("/api/inventory/", proxy(inventoryURL, "/api"))
	mux.HandleFunc("/api/payments/", proxy(paymentURL, "/api"))
	mux.HandleFunc("/api/orders", proxy(orderURL, "/api"))
	mux.HandleFunc("/api/orders/", proxy(orderURL, "/api"))
	mux.HandleFunc("/api/checkout", checkoutProxy(orderURL))

	platform.StartServer("api-gateway", platform.Env("PORT", ":8080"), mux)
}

func proxy(targetRawURL string, stripPrefix string) http.HandlerFunc {
	target, err := url.Parse(targetRawURL)
	if err != nil {
		log.Fatalf("invalid target URL %q: %v", targetRawURL, err)
	}

	reverseProxy := httputil.NewSingleHostReverseProxy(target)
	originalDirector := reverseProxy.Director
	reverseProxy.Director = func(r *http.Request) {
		originalDirector(r)
		r.URL.Path = strings.TrimPrefix(r.URL.Path, stripPrefix)
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		r.Host = target.Host
	}

	return func(w http.ResponseWriter, r *http.Request) {
		reverseProxy.ServeHTTP(w, r)
	}
}

func checkoutProxy(orderURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !platform.RequireMethod(w, r, http.MethodPost) {
			return
		}

		r.URL.Path = "/api/orders"
		proxy(orderURL, "/api").ServeHTTP(w, r)
	}
}
