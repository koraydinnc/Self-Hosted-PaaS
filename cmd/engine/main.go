package main

import (
	"engine/internal/api"
	"engine/internal/database"
	"log"
)

func main() {
	db, err := database.Init("engine.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	addr := ":8085"
	srv := api.New(addr, "v0.1.0", db)
	log.Printf("Starting server on http://localhost%s", srv.Addr())
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
