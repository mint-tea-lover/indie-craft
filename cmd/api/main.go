package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/mint-tea-lover/indie-craft/internal/httpapi"
)

func main() {
	mux := http.NewServeMux()

	if err := godotenv.Load(); err != nil {
		log.Printf("could not load .env: %v", err)
	}

	portString := os.Getenv("PORT")

	if portString == "" {
		log.Fatal("PORT is not found")
	}

	log.Printf("Listening on port %v", portString)

	mux.HandleFunc("GET /projects", httpapi.ListProjects)
	mux.HandleFunc("GET /projects/{id}", httpapi.GetProject)

	log.Fatal(http.ListenAndServe(":"+portString, mux))
}
