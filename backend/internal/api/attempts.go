package api

import (
	"encoding/json"
	"net/http"

	"kpss/backend/internal/auth"
	"kpss/backend/internal/tests"
)

// POST /api/v1/attempts — kullanıcının çözüm sonucunu kaydeder (auth gerekli).
func (s *Server) handleAttemptKaydet(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserID(r.Context())
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "giriş gerekli")
		return
	}

	var body struct {
		TestID      string  `json:"test_id"`
		Answers     string  `json:"answers"`
		Correct     int     `json:"correct"`
		Wrong       int     `json:"wrong"`
		Blank       int     `json:"blank"`
		Net         float64 `json:"net"`
		DurationSec int     `json:"duration_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "geçersiz JSON")
		return
	}
	if body.TestID == "" || body.Answers == "" {
		writeError(w, http.StatusBadRequest, "test_id ve answers gerekli")
		return
	}

	if err := s.tstSvc.SaveAttempt(r.Context(), userID, tests.Attempt{
		TestID:      body.TestID,
		Answers:     body.Answers,
		Correct:     body.Correct,
		Wrong:       body.Wrong,
		Blank:       body.Blank,
		Net:         body.Net,
		DurationSec: body.DurationSec,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

// GET /api/v1/analiz — konu bazlı doğru/yanlış/boş/net (auth gerekli).
func (s *Server) handleAnaliz(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserID(r.Context())
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "giriş gerekli")
		return
	}
	stats, err := s.tstSvc.UserAnaliz(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if stats == nil {
		stats = []tests.KonuAnaliz{}
	}
	writeJSON(w, http.StatusOK, stats)
}

// GET /api/v1/attempts — kullanıcının geçmiş çözümleri (auth gerekli).
func (s *Server) handleAttempts(w http.ResponseWriter, r *http.Request) {
	userID := auth.UserID(r.Context())
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "giriş gerekli")
		return
	}
	attempts, err := s.tstSvc.AttemptsList(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if attempts == nil {
		attempts = []tests.Attempt{}
	}
	writeJSON(w, http.StatusOK, attempts)
}
