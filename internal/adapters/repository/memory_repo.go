package repository

import (
	"errors"
	"sync"
	"url-shortener/internal/core/domain"
)

// MemoryRepository stores URLs in computer memory (RAM)
// This is an ADAPTER in hexagonal architecture!
// It IMPLEMENTS the URLRepository interface (contract) from ports
//
// Think of it like a whiteboard:
// - Fast to write and read
// - But when you turn off the computer, it's all erased!
// - Perfect for learning and testing!
//
// In production, you'd swap this with a PostgreSQL or MongoDB adapter
// The CORE wouldn't change - just swap the adapter!
type MemoryRepository struct {
	urls   map[string]*domain.URL // Map: shortCode -> URL object
	nextID int                     // Counter for generating IDs
	mu     sync.RWMutex            // Mutex: ensures thread-safety
}

// NewMemoryRepository creates a new in-memory storage
// It's like getting a fresh whiteboard!
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		urls:   make(map[string]*domain.URL), // Empty map
		nextID: 1,                             // Start IDs from 1
	}
}

// Save stores a URL in memory
// The mutex ensures only one goroutine writes at a time (like a "talking stick")
func (r *MemoryRepository) Save(url *domain.URL) error {
	r.mu.Lock()         // Lock the door - no one else can write now
	defer r.mu.Unlock() // Unlock when we're done (defer = "do this at the end")
	
	// Check if this short code already exists
	// We don't want duplicates!
	if _, exists := r.urls[url.ShortCode]; exists {
		return errors.New("short code already exists")
	}
	
	// Give it an ID number
	url.ID = r.nextID
	r.nextID++ // Increment for next URL
	
	// Store it in the map
	// Key: shortCode, Value: the URL object
	r.urls[url.ShortCode] = url
	
	return nil // Success!
}

// FindByShortCode looks up a URL by its short code
// Like searching for a book by its call number in a library
func (r *MemoryRepository) FindByShortCode(shortCode string) (*domain.URL, error) {
	r.mu.RLock()         // Read lock - multiple people can read at same time
	defer r.mu.RUnlock() // Unlock when done
	
	// Look it up in the map
	url, exists := r.urls[shortCode]
	if !exists {
		return nil, errors.New("URL not found")
	}
	
	return url, nil
}

// FindByID looks up a URL by its ID number
// We have to search through all URLs because our map is organized by shortCode
func (r *MemoryRepository) FindByID(id int) (*domain.URL, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// Loop through all URLs
	for _, url := range r.urls {
		if url.ID == id {
			return url, nil // Found it!
		}
	}
	
	return nil, errors.New("URL not found")
}

// FindAll returns all URLs we have stored
// Like dumping out your entire toy box to see what you have
func (r *MemoryRepository) FindAll() ([]*domain.URL, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// Create a slice (list) to hold all URLs
	// Preallocate space for efficiency
	urls := make([]*domain.URL, 0, len(r.urls))
	
	// Add each URL to the list
	for _, url := range r.urls {
		urls = append(urls, url)
	}
	
	return urls, nil
}

// IncrementClicks increases the click count by 1
// This happens every time someone uses the short link!
func (r *MemoryRepository) IncrementClicks(shortCode string) error {
	r.mu.Lock()         // Need write lock because we're changing data
	defer r.mu.Unlock()
	
	// Find the URL
	url, exists := r.urls[shortCode]
	if !exists {
		return errors.New("URL not found")
	}
	
	// Increase the counter!
	url.Clicks++
	
	return nil
}
