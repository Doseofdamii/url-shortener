package services

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"
)

// URLService contains all the SMART LOGIC for URL shortening
// This is the BRAIN of our application!
// It doesn't know about databases or HTTP - it just knows the BUSINESS RULES
type URLService struct {
	repo ports.URLRepository // The storage we'll use (could be anything!)
}

// NewURLService creates a new URL service
// Give it a repository (storage), and it's ready to work!
func NewURLService(repo ports.URLRepository) *URLService {
	return &URLService{
		repo: repo,
	}
}

// ShortenURL takes a long URL and makes it short!
// This is where the MAGIC happens!
//
// Steps:
// 1. Validate the URL (make sure it's not empty)
// 2. Generate a random short code
// 3. Create a URL object
// 4. Save it to storage
// 5. Return the result!
func (s *URLService) ShortenURL(originalURL string) (*domain.URL, error) {
	// Step 1: Validation - make sure they gave us something!
	if originalURL == "" {
		return nil, errors.New("URL cannot be empty")
	}
	
	// Step 2: Generate a random 6-character code
	// This is like generating a random locker combination!
	shortCode, err := s.generateShortCode()
	if err != nil {
		return nil, errors.New("failed to generate short code")
	}
	
	// Step 3: Create the URL object using our domain factory
	url := domain.NewURL(originalURL, shortCode)
	
	// Step 4: Ask the repository to save it
	// The service doesn't care HOW it's saved - that's the repo's job!
	err = s.repo.Save(url)
	if err != nil {
		return nil, errors.New("failed to save URL")
	}
	
	// Step 5: Success! Return the URL object
	return url, nil
}

// GetOriginalURL finds the original URL from a short code
// Like a treasure hunt - give me "abc123", I'll find the long URL!
//
// This also increments the click counter (for analytics!)
func (s *URLService) GetOriginalURL(shortCode string) (*domain.URL, error) {
	// Validation
	if shortCode == "" {
		return nil, errors.New("short code cannot be empty")
	}
	
	// Look it up in storage
	url, err := s.repo.FindByShortCode(shortCode)
	if err != nil {
		return nil, errors.New("short URL not found")
	}
	
	// Increase the click counter (someone used this link!)
	// We don't care if this fails - it's not critical
	_ = s.repo.IncrementClicks(shortCode)
	
	return url, nil
}

// GetAllURLs returns all shortened URLs
// Like opening your toy box and seeing everything inside!
func (s *URLService) GetAllURLs() ([]*domain.URL, error) {
	urls, err := s.repo.FindAll()
	if err != nil {
		return nil, errors.New("failed to retrieve URLs")
	}
	
	return urls, nil
}

// GetURLByID finds a specific URL by its ID
func (s *URLService) GetURLByID(id int) (*domain.URL, error) {
	if id <= 0 {
		return nil, errors.New("invalid ID")
	}
	
	url, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("URL not found")
	}
	
	return url, nil
}

// generateShortCode creates a random 6-character code
// This is a PRIVATE method (lowercase) - only this service can use it!
//
// How it works:
// 1. Generate 6 random bytes
// 2. Convert to base64 (readable characters)
// 3. Take first 6 characters
// 4. Result: something like "aB3xY9"
func (s *URLService) generateShortCode() (string, error) {
	// Create a slice to hold 6 random bytes
	b := make([]byte, 6)
	
	// Fill it with random data from crypto/rand (very secure!)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	
	// Convert bytes to a URL-safe base64 string
	// Then take only the first 6 characters
	// This gives us codes like: "aB3xY9", "kL8mN2", etc.
	code := base64.URLEncoding.EncodeToString(b)[:6]
	
	return code, nil
}
