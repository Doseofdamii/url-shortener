package main

import (
	"fmt"
	"log"
	"net/http"
	
	httpAdapter "url-shortener/internal/adapters/http"
	"url-shortener/internal/adapters/repository"
	"url-shortener/internal/core/services"
)

func main() {
	// Welcome message!
	fmt.Println("=" + string(make([]byte, 50)) + "=")
	fmt.Println("🚀 URL Shortener Service Starting...")
	fmt.Println("=" + string(make([]byte, 50)) + "=")
	fmt.Println()
	
	// STEP 1: Create the Repository (Storage Layer)
	// This is the ADAPTER for data storage
	// Right now it's in-memory, but we could swap it for PostgreSQL later!
	repo := repository.NewMemoryRepository()
	fmt.Println("✅ Repository initialized (In-Memory Storage)")
	
	// STEP 2: Create the Service (Business Logic Layer)
	// This is the CORE of hexagonal architecture
	// It contains all the smart logic for URL shortening
	// It doesn't know about HTTP or databases - just business rules!
	service := services.NewURLService(repo)
	fmt.Println("✅ URL Service created (Business Logic)")
	
	// STEP 3: Create the Handler (HTTP Layer)
	// This is the ADAPTER for HTTP
	// It translates HTTP requests into calls to our service
	// This is also the CONTROLLER in MVC pattern!
	handler := httpAdapter.NewHandler(service)
	fmt.Println("✅ HTTP Handlers initialized (Controllers)")
	
	// STEP 4: Setup Routes (The Menu!)
	// Maps URL paths to handler functions
	router := httpAdapter.SetupRoutes(handler)
	fmt.Println("✅ Routes configured")
	
	fmt.Println()
	fmt.Println("=" + string(make([]byte, 50)) + "=")
	
	// STEP 5: Start the Server!
	port := "8080"
	fmt.Printf("🌐 Server is running on http://localhost:%s\n", port)
	fmt.Println()
	fmt.Println("📝 Available Endpoints:")
	fmt.Println("   POST   /shorten      - Create a short URL")
	fmt.Println("                          Body: {\"url\": \"https://example.com\"}")
	fmt.Println()
	fmt.Println("   GET    /urls         - List all shortened URLs")
	fmt.Println("   GET    /stats        - View statistics")
	fmt.Println("   GET    /:shortCode   - Redirect to original URL")
	fmt.Println()
	fmt.Println("=" + string(make([]byte, 50)) + "=")
	fmt.Println()
	fmt.Println("💡 Example Commands:")
	fmt.Println()
	fmt.Println("Create a short URL:")
	fmt.Println(`   curl -X POST http://localhost:8080/shorten \`)
	fmt.Println(`        -H "Content-Type: application/json" \`)
	fmt.Println(`        -d '{"url":"https://www.google.com"}'`)
	fmt.Println()
	fmt.Println("List all URLs:")
	fmt.Println("   curl http://localhost:8080/urls")
	fmt.Println()
	fmt.Println("View stats:")
	fmt.Println("   curl http://localhost:8080/stats")
	fmt.Println()
	fmt.Println("=" + string(make([]byte, 50)) + "=")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop the server")
	fmt.Println()
	
	// Start listening for HTTP requests!
	// This is a BLOCKING call - the program waits here forever
	// (until you press Ctrl+C to stop it)
	err := http.ListenAndServe(":"+port, router)
	if err != nil {
		log.Fatal("❌ Server failed to start:", err)
	}
}
