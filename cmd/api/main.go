package main

import (
	"log"
	"net"
	"net/http"
	"os"

	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/mint-tea-lover/indie-craft/internal/application"
	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/httpapi"
	"github.com/mint-tea-lover/indie-craft/internal/postgres"
	"github.com/mint-tea-lover/indie-craft/internal/project"
	"github.com/mint-tea-lover/indie-craft/internal/vacancy"
)

func main() {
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

	allowInsecureSessionCookie := os.Getenv("ALLOW_INSECURE_SESSION_COOKIE") == "true"
	bindHost := os.Getenv("BIND_HOST")
	if bindHost == "" && allowInsecureSessionCookie {
		bindHost = "localhost"
	}
	addr := net.JoinHostPort(bindHost, portString)
	log.Printf("Listening on %s", addr)

	projectRepo := postgres.NewProjectRepository(pool)
	projectService := project.NewService(projectRepo)
	userRepo := postgres.NewUserRepository(pool)
	sessionRepo := postgres.NewSessionRepository(pool)
	authService := auth.NewService(userRepo, sessionRepo)
	vacancyRepo := postgres.NewVacancyRepository(pool)
	vacancyService := vacancy.NewService(vacancyRepo)
	applicationRepo := postgres.NewApplicationRepository(pool)
	applicationService := application.NewService(applicationRepo)
	catalogRepo := postgres.NewCatalogRepository(pool)
	api := httpapi.New(projectService, vacancyService, applicationService, authService, catalogRepo, allowInsecureSessionCookie)

	log.Fatal(http.ListenAndServe(addr, api.Routes()))
}
