package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Serve static files from current directory
	fs := http.FileServer(http.Dir("."))
	
	// Add CORS headers for development
	corsHandler := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
			
			if r.Method == "OPTIONS" {
				return
			}
			
			h.ServeHTTP(w, r)
		})
	}

	// Setup routes
	http.Handle("/", corsHandler(fs))
	
	// Custom route for root to serve index.html
	http.HandleFunc("/app", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		http.ServeFile(w, r, "index.html")
	})

	port := 3000
	fmt.Printf("🌐 Frontend server starting on port %d\n", port)
	fmt.Printf("📱 Open your browser and go to: http://localhost:%d\n", port)
	fmt.Printf("🔗 Direct link to app: http://localhost:%d/app\n", port)
	fmt.Printf("📝 Make sure your backend is running on http://localhost:8080\n")
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}
