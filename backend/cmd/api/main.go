package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kpss/backend/internal/ai"
	"kpss/backend/internal/algo"
	"kpss/backend/internal/api"
	"kpss/backend/internal/config"
	"kpss/backend/internal/db"
	"kpss/backend/internal/questions"
	"kpss/backend/internal/supabase"
	"kpss/backend/internal/tests"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store, err := questions.NewStore(cfg.QuestionDir)
	if err != nil {
		log.Fatalf("questions: %v", err)
	}

	var pool *pgxpool.Pool
	if cfg.DatabaseURL != "" {
		var err error
		pool, err = db.Connect(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Printf("uyari: DB baglanti hatasi (saglik ucu db durumunu bildirecek): %v", err)
		} else {
			defer pool.Close()
		}
	}

	var sb *supabase.Client
	// Admin aracı test yazarken RLS'i bypass etmek için service_role key kullanılır.
	if cfg.SupabaseURL != "" && cfg.SupabaseServiceRole != "" {
		sb = supabase.New(cfg.SupabaseURL, cfg.SupabaseServiceRole)
	}

	aiClient := ai.New(cfg.GeminiAPIKey, cfg.GeminiModel)
	tstSvc := tests.NewService(store, sb, cfg.DevTestsPath, cfg.DistributionCSV)
	algoSvc := algo.New(aiClient, store)

	srv := api.NewServer(cfg, pool, store, tstSvc, algoSvc)

	httpServer := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: srv.Routes(),
	}

	go func() {
		log.Printf("API %s portunda çalışıyor", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = httpServer.Shutdown(shutdownCtx)
}
