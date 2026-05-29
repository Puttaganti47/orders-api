package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	store := NewStore()
	h := NewHandler(store)

	// Go 1.22+ method-aware routing in the standard library.
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", h.CreateOrder)
	mux.HandleFunc("GET /orders", h.ListOrders)
	mux.HandleFunc("GET /orders/{id}", h.GetOrder)
	mux.HandleFunc("PUT /orders/{id}", h.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", h.DeleteOrder)

	// API key comes from the environment; a default is used for local dev.
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		apiKey = "dev-secret-key"
		log.Println("WARNING: API_KEY not set, using insecure default 'dev-secret-key'")
	}

	// Wrap everything except /health in auth.
	authed := apiKeyAuth(apiKey, mux)
	root := http.NewServeMux()
	root.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	root.Handle("/", authed)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("orders-api listening on %s", addr)
	if err := http.ListenAndServe(addr, root); err != nil {
		log.Fatal(err)
	}
}
