package main

import (
	"fmt"  // Import os package
	"time" // Import time package

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/db"
)

func main() {
	fmt.Println("User service starting...") // ADD THIS LINE
	// Optional: Add a small delay to ensure logs might flush
	time.Sleep(1 * time.Second)

	// Check if config panics (add logging inside config if needed)
	// conf := config.GetInstance()
	// fmt.Println("Config loaded:", conf) // Example

	db.Migrate()
	fmt.Println("Migration attempted.") // Add logging after potentially problematic calls
	// db.Seed() // Comment out seeding temporarily if needed
	// fmt.Println("Seeding attempted.")

	fmt.Println("Initialization complete. Service should run now.")
	// If your app is meant to be a long-running server,
	// you need something here to keep it running, e.g., starting an HTTP server.
	// If main() just finishes, the container WILL exit.
	// Example: keep it running forever for debugging
	select {} // Blocks forever
}
