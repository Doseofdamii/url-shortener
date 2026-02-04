package ports

import "url-shortener/internal/core/domain"

// URLRepository is like a CONTRACT that says:
// "Anyone who wants to store URLs MUST be able to do these things!"
// 
// This is the HEXAGONAL PATTERN in action!
// The CORE (business logic) doesn't care HOW you store data
// It just says "you MUST be able to do these operations"
// 
// Could be: Memory, PostgreSQL, MongoDB, Redis - doesn't matter!
// As long as they follow this contract!
type URLRepository interface {
	// Save stores a new URL
	// Input: a URL object
	// Output: error if something went wrong
	Save(url *domain.URL) error
	
	// FindByShortCode looks up a URL using its short code (like "abc123")
	// Input: the short code string
	// Output: the URL object, or error if not found
	FindByShortCode(shortCode string) (*domain.URL, error)
	
	// FindByID looks up a URL using its ID number
	// Input: the ID number
	// Output: the URL object, or error if not found
	FindByID(id int) (*domain.URL, error)
	
	// FindAll returns ALL the URLs we have stored
	// Output: a list of all URLs, or error
	FindAll() ([]*domain.URL, error)
	
	// IncrementClicks increases the click counter by 1
	// Input: the short code
	// Output: error if something went wrong
	IncrementClicks(shortCode string) error
}
