package main

import "github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/db"

func main() {
	db.Migrate()
	db.Seed()
}
