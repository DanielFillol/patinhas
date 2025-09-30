package main

import (
	"log"

	"github.com/DanielFillol/patinhas/api"
	"github.com/DanielFillol/patinhas/store"
)

func init() {
	db, err := store.SetDatabase()
	if err != nil {
		log.Printf("error setting database: %v", err)
		return
	}

	api.DB = db
}

func main() {
	// Handle incoming HTTP requests.
	log.Println("-	Listening and serving...")
	err := api.HandleRequests()
	if err != nil {
		log.Fatalf("Error handling requests: %v", err)
	}
}
