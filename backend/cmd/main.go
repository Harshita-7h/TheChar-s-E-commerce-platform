package main

import (
	"database/sql"
	"ecommerce-app/backend/internal/cache"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/lib/pq" // Postgres driver

	"ecommerce-app/backend/graph"           // your resolver package
	"ecommerce-app/backend/graph/generated" // generated code

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gorilla/mux"
)

func main() {
	// Connect to PostgreSQL database
	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}
	dbConn, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	// Read Redis connection info from environment variables
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDBStr := os.Getenv("REDIS_DB")
	redisDB := 0
	if redisDBStr != "" {
		if dbNum, err := strconv.Atoi(redisDBStr); err == nil {
			redisDB = dbNum
		}
	}

	// Connect to Redis cache
	redisClient := cache.NewRedisClient(redisAddr, redisPassword, redisDB)
	defer redisClient.Client.Close()

	// Set up GraphQL server
	srv := handler.NewDefaultServer(
		generated.NewExecutableSchema(
			generated.Config{Resolvers: &graph.Resolver{}},
		),
	)
	// Set up router
	r := mux.NewRouter()
	r.Handle("/", playground.Handler("GraphQL playground", "/query"))
	r.Handle("/query", srv)

	// Start server
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
