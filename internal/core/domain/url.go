package domain

import "time"

// URL represents a shortened URL in our system
// Think of this as a "definition" of what a URL looks like
// Every shortened URL has these properties
type URL struct {
	ID          int       `json:"id"`           // Unique number (like a student ID)
	OriginalURL string    `json:"original_url"` // The long URL user gave us
	ShortCode   string    `json:"short_code"`   // The short version we created (abc123)
	CreatedAt   time.Time `json:"created_at"`   // When was it created?
	Clicks      int       `json:"clicks"`       // How many times has someone clicked it?
}

// NewURL creates a new URL object
// It's like a factory that makes URLs!
// Give it a long URL and short code, it builds a complete URL object
func NewURL(originalURL, shortCode string) *URL {
	return &URL{
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		CreatedAt:   time.Now(), // Automatically set to right now
		Clicks:      0,          // Start with zero clicks
	}
}
