package main

import (
	"context"
	"log"

	"journeyfit/api/internal/config"
	"journeyfit/api/internal/db"
	"journeyfit/api/migrations"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	pools, err := db.NewPools(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pools.Close()
	if err := db.Migrate(ctx, pools.Admin, migrations.FS, cfg.AppDBRole); err != nil {
		log.Fatalf("migrate failed: %v", err)
	}
	log.Println("migrations applied")
}
