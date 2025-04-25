package main

import (
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/db"
)

func main() {
	fmt.Println("User service starting...")
	time.Sleep(1 * time.Second)

	db.Migrate()
	fmt.Println("Migration attempted.")

	fmt.Println("Initialization complete. Service should run now.")
	select {}
}
