package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func main() {
	targetURL := os.Getenv("UPSTREAM_URL")
	if targetURL == "" {
		targetURL = "https://api.openai.com"
	}
	apiKey := os.Getenv("UPSTREAM_API_KEY")
	if apiKey == "" {
		log.Fatal("UPSTREAM_API_KEY environment variable is required")
	}

	target, err := url.Parse(targetURL)
	if err != nil {
		log.Fatalf("Invalid UPSTREAM_URL: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	// Log proxy actions
	proxy.ModifyResponse = func(r *http.Response) error {
		log.Printf("→ %s %s | %d (%s)",
			r.Request.Method, r.Request.URL.Path, r.StatusCode,
			time.Since(time.Now()).Truncate(time.Millisecond))
		return nil
	}

	// Handle proxy errors
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("✗ Proxy error: %v", err)
		http.Error(w, `{"error":"upstream request failed"}`, http.StatusBadGateway)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		// Inject API key — client never sees upstream keys
		r.Host = target.Host
		r.URL.Host = target.Host
		r.URL.Scheme = target.Scheme
		r.Header.Set("Authorization", "Bearer "+apiKey)

		proxy.ServeHTTP(w, r)
	})

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"llm-gateway"}`))
	})

	addr := ":8080"
	log.Printf("🚀 LLM Gateway running on %s → %s", addr, targetURL)
	log.Printf("   Health: http://localhost%s/health", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
