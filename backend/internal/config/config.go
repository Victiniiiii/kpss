package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	SupabaseURL         string
	SupabaseJWTSecret   string
	SupabaseAnonKey     string
	SupabaseServiceRole string
	DatabaseURL         string
	QuestionDir         string
	DistributionCSV     string
	GeminiAPIKey        string
	GeminiModel         string
	AdminDevMode        bool
	DevTestsPath        string
	SiteURL             string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:                getEnv("PORT", "8080"),
		SupabaseURL:         os.Getenv("SUPABASE_URL"),
		SupabaseJWTSecret:   os.Getenv("SUPABASE_JWT_SECRET"),
		SupabaseAnonKey:     os.Getenv("SUPABASE_ANON_KEY"),
		SupabaseServiceRole: os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		QuestionDir:         getEnv("QUESTION_DIR", "../questions"),
		DistributionCSV:     getEnv("DISTRIBUTION_CSV", "../sorudagilimi.csv"),
		GeminiAPIKey:        os.Getenv("GEMINI_API_KEY"),
		GeminiModel:         getEnv("GEMINI_MODEL", "gemini-3.5-flash-lite"),
		AdminDevMode:        os.Getenv("ADMIN_DEV_MODE") == "true",
		DevTestsPath:        getEnv("DEV_TESTS_PATH", "../web/src/data/dev-tests.json"),
		SiteURL:             getEnv("SITE_URL", "http://localhost:5173"),
	}

	// Supabase/DB olmadan da local çalışma desteklenir.
	// Auth/DB özellikleri yalnızca gerekli config varsa aktifleşir.
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
