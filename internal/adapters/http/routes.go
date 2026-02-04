package http

import "net/http"

// SetupRoutes configures all the URL paths (routes)
// This is like creating a MAP that says:
// "If someone asks for THIS path, send them to THAT handler!"
//
// Think of it like a restaurant menu:
// - Appetizers -> Kitchen Station A
// - Main Course -> Kitchen Station B
// - Desserts -> Kitchen Station C
func SetupRoutes(handler *Handler) *http.ServeMux {
	// Create a new router (multiplexer)
	mux := http.NewServeMux()
	
	// Route 1: POST /shorten
	// Purpose: Create a new short URL
	// Example: curl -X POST http://localhost:8080/shorten -d '{"url":"https://google.com"}'
	mux.HandleFunc("/shorten", handler.ShortenURL)
	
	// Route 2: GET /urls
	// Purpose: List all shortened URLs
	// Example: curl http://localhost:8080/urls
	mux.HandleFunc("/urls", handler.GetAllURLs)
	
	// Route 3: GET /stats
	// Purpose: Show statistics
	// Example: curl http://localhost:8080/stats
	mux.HandleFunc("/stats", handler.GetStats)
	
	// Route 4: GET /{shortCode}
	// Purpose: Redirect to original URL
	// This catches EVERYTHING else (it's the catch-all route)
	// Example: visiting http://localhost:8080/abc123 redirects to original URL
	// IMPORTANT: This MUST be last! Otherwise it catches everything!
	mux.HandleFunc("/", handler.RedirectURL)
	
	return mux
}
