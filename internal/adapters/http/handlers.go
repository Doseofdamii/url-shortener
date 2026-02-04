package http

import (
	"encoding/json"
	"net/http"
	"url-shortener/internal/core/services"
)

// Handler manages all HTTP requests
// This is the CONTROLLER in MVC pattern!
// It's like a receptionist - takes requests and routes them to the right place
//
// It's also an ADAPTER in hexagonal architecture
// It adapts HTTP requests to our core business logic
type Handler struct {
	service *services.URLService // The brain that does the work
}

// NewHandler creates a new HTTP handler
// Give it a service, and it's ready to handle requests!
func NewHandler(service *services.URLService) *Handler {
	return &Handler{
		service: service,
	}
}

// ShortenURL handles POST /shorten requests
// Someone sends us a long URL, we send back a short one!
//
// Expected input (JSON):
// {
//   "url": "https://www.example.com/very/long/url"
// }
//
// Response (JSON):
// {
//   "short_code": "abc123",
//   "original_url": "https://...",
//   "short_url": "http://localhost:8080/abc123"
// }
func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	// Step 1: Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed - use POST", http.StatusMethodNotAllowed)
		return
	}
	
	// Step 2: Parse the JSON body
	// Create a struct to hold the incoming data
	var request struct {
		URL string `json:"url"`
	}
	
	// Decode the JSON from the request body
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid request body - expected JSON with 'url' field", http.StatusBadRequest)
		return
	}
	
	// Step 3: Validate - make sure they sent a URL
	if request.URL == "" {
		http.Error(w, "URL field cannot be empty", http.StatusBadRequest)
		return
	}
	
	// Step 4: Ask the service to shorten it!
	// The service does all the smart work
	url, err := h.service.ShortenURL(request.URL)
	if err != nil {
		http.Error(w, "Failed to shorten URL: "+err.Error(), http.StatusInternalServerError)
		return
	}
	
	// Step 5: Send back the result as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"short_code":   url.ShortCode,
		"original_url": url.OriginalURL,
		"short_url":    "http://localhost:8080/" + url.ShortCode,
		"created_at":   url.CreatedAt,
	})
}

// RedirectURL handles GET /:shortCode requests
// Someone visits our short link, we redirect them to the original URL!
//
// Example: User visits http://localhost:8080/abc123
// We look up abc123, find https://google.com, and redirect them there!
func (h *Handler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	// Get the short code from the URL path
	// Example: "/abc123" -> we want "abc123"
	shortCode := r.URL.Path[1:] // Remove the leading "/"
	
	// Handle the special case of root path "/"
	if shortCode == "" {
		// Show a welcome message
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Welcome to URL Shortener!",
			"usage":   "POST /shorten with {\"url\": \"...\"} to create short URLs",
		})
		return
	}
	
	// Special route - don't try to redirect /urls
	if shortCode == "urls" {
		return // Let the /urls handler handle this
	}
	
	// Ask the service to find the original URL
	url, err := h.service.GetOriginalURL(shortCode)
	if err != nil {
		http.Error(w, "Short URL not found - check your code!", http.StatusNotFound)
		return
	}
	
	// REDIRECT! Send them to the original URL
	// 301 = Permanent redirect (browser might cache it)
	http.Redirect(w, r, url.OriginalURL, http.StatusMovedPermanently)
}

// GetAllURLs handles GET /urls requests
// Shows all shortened URLs we have (like viewing your history!)
//
// Response (JSON):
// [
//   {
//     "id": 1,
//     "original_url": "https://...",
//     "short_code": "abc123",
//     "clicks": 5,
//     "created_at": "2024-01-01T12:00:00Z"
//   },
//   ...
// ]
func (h *Handler) GetAllURLs(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed - use GET", http.StatusMethodNotAllowed)
		return
	}
	
	// Ask the service for all URLs
	urls, err := h.service.GetAllURLs()
	if err != nil {
		http.Error(w, "Failed to retrieve URLs: "+err.Error(), http.StatusInternalServerError)
		return
	}
	
	// Send back as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(urls)
}

// GetStats handles GET /stats requests
// Shows statistics about the service
func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	urls, err := h.service.GetAllURLs()
	if err != nil {
		http.Error(w, "Failed to get stats", http.StatusInternalServerError)
		return
	}
	
	// Calculate total clicks
	totalClicks := 0
	for _, url := range urls {
		totalClicks += url.Clicks
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_urls":   len(urls),
		"total_clicks": totalClicks,
	})
}
