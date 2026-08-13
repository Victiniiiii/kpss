package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"kpss/backend/internal/auth"
	"kpss/backend/internal/questions"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	dbStatus := "ok"
	if s.pool != nil {
		if err := s.pool.Ping(r.Context()); err != nil {
			dbStatus = "unreachable"
		}
	} else {
		dbStatus = "not_configured"
	}

	status := http.StatusOK
	if dbStatus != "ok" {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, map[string]string{"status": "ok", "db": dbStatus})
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			writeError(w, http.StatusUnauthorized, "token eksik")
			return
		}

		userID, err := auth.VerifySupabase(token, s.cfg.SupabaseJWTSecret, s.cfg.SupabaseURL)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "geçersiz token")
			return
		}

		next.ServeHTTP(w, r.WithContext(auth.WithUserID(r.Context(), userID)))
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserID(r.Context())
	writeJSON(w, http.StatusOK, map[string]string{"user_id": userID})
}

// GET /api/v1/konular — ders/konu bazında soru sayıları
func (s *Server) handleKonular(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Refresh(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.store.Topics())
}

// GET /api/v1/sorular?kaynak=cikmis&ders=tarih&konu=kurtulus_savasi
func (s *Server) handleSorular(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Refresh(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	q := r.URL.Query()
	qs := s.store.Questions(
		questions.Source(q.Get("kaynak")),
		q.Get("ders"),
		q.Get("konu"),
	)
	if qs == nil {
		qs = []questions.Question{}
	}
	writeJSON(w, http.StatusOK, qs)
}

// GET /api/v1/deneme-dagilimi — sorudagilimi.csv içeriği
func (s *Server) handleDenemeDagilimi(w http.ResponseWriter, r *http.Request) {
	dist, err := questions.LoadDistribution(s.cfg.DistributionCSV)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if dist == nil {
		dist = []questions.Distribution{}
	}
	writeJSON(w, http.StatusOK, dist)
}
