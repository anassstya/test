package main

// @title Subscriptions Service API
// @version 1.0
// @description REST API для управления онлайн-подписками пользователей.
// @host localhost:8080
// @BasePath /

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/anassstya/subscriptions-service/internal/handler"
	"github.com/anassstya/subscriptions-service/internal/repository"
	"github.com/anassstya/subscriptions-service/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	_ "github.com/anassstya/subscriptions-service/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("cannot ping db: %v", err)
	}
	log.Println("Connected to PostgreSQL!")

	repo := repository.NewPostgresSubscriptionRepo(db)
	svc := service.NewSubscriptionService(repo)
	h := handler.NewSubscriptionHandler(svc)

	r := chi.NewRouter()

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	h.RegisterRoutes(r)

	log.Printf("Starting server on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
