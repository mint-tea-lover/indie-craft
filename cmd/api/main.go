package main

import (
	"log"
	"net/http"
	"os"

	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/mint-tea-lover/indie-craft/internal/httpapi"
	"time"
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

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		cancel()
		log.Fatalf("create database pool: %v", err)
	}
	defer pool.Close()

	err = pool.Ping(ctx)
	cancel()

	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	log.Printf("Listening on port %v", portString)

	mux.HandleFunc("GET /projects", httpapi.ListProjects)
	mux.HandleFunc("GET /projects/{id}", httpapi.GetProject)

	log.Fatal(http.ListenAndServe(":"+portString, mux))
}
