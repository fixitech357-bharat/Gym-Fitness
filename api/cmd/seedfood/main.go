package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"journeyfit/api/internal/config"
	"journeyfit/api/internal/foodlib"
)

// seedfood runs the idempotent food library seed against ADMIN_DATABASE_URL.
func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, cfg.AdminDatabaseURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()
	cats, foods, err := foodlib.Seed(ctx, pool)
	if err != nil {
		log.Fatalf("seed food library: %v", err)
	}
	log.Printf("food library seed done: %d categories, %d new foods", cats, foods)
}
