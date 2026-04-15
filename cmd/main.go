package main

import (
	"log"
	"net/http"
)

func main() {
	// Declaring a new serve mux for routing.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", Home)
	mux.HandleFunc("POST /ascii-art", AsciiArt)

	log.Print("Your server is running on port http://localhost:8080")
	// Starting our server on port 8080
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
