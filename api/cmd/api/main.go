package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"journeyfit/api/internal/config"
	"journeyfit/api/internal/db"
	"journeyfit/api/internal/foodlib"
	"journeyfit/api/internal/httpapi"
	"journeyfit/api/migrations"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(cfg.UploadDir+"/logos", 0o755); err != nil {
		log.Fatalf("create upload dir: %v", err)
	}
	pools, err := db.NewPools(ctx, cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pools.Close()

	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, pools.Admin, migrations.FS, cfg.AppDBRole); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		log.Printf("migrations applied")
		if cats, foods, serr := foodlib.Seed(ctx, pools.Admin); serr != nil {
			log.Printf("food library seed warning: %v", serr)
		} else if foods > 0 {
			log.Printf("food library seeded: %d categories, %d new foods", cats, foods)
		}
	}

	srv := httpapi.New(cfg, pools)

	// Background reminder + outbox worker (single-instance mutex inside jobs).
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				jobCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
				if counts, err := srv.RunNotificationJobs(jobCtx); err != nil {
					log.Printf("background jobs error: %v", err)
				} else if len(counts) > 0 {
					log.Printf("background jobs: %v", counts)
				}
				cancel()
			}
		}
	}()

	addr := cfg.Host + ":" + cfg.Port
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      70 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("JourneyFitDaily API listening on http://%s (env=%s, payment=upi, db_role=%s)", addr, cfg.Env, cfg.AppDBRole)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
