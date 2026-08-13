package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"kpss/backend/internal/auth"
	"kpss/backend/internal/questions"
	"kpss/backend/internal/tests"
)

// adminAuth, /admin rotaları için jenerik auth:
// - Supabase yapılandırılmışsa JWT doğrulanır.
// - Değilse (veya admin dev mod) istek geçer.
func (s *Server) adminAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.AdminDevMode {
			next.ServeHTTP(w, r)
			return
		}
		if s.cfg.SupabaseJWTSecret == "" {
			next.ServeHTTP(w, r)
			return
		}

		header := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			writeError(w, http.StatusUnauthorized, "token eksik")
			return
		}

		if _, err := auth.VerifyHS256(token, s.cfg.SupabaseJWTSecret); err != nil {
			writeError(w, http.StatusUnauthorized, "geçersiz token")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// GET /admin/api/konular — ders/konu + sayılar
func (s *Server) handleAdminKonular(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Refresh(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.store.Topics())
}

// GET /admin/api/cikmis?ders=&konu= — AI kaynağı olarak seçilebilir çıkmış sorular
func (s *Server) handleAdminCikmis(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Refresh(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	q := r.URL.Query()
	qs := s.store.Questions(questions.SourceCikmis, q.Get("ders"), q.Get("konu"))
	if qs == nil {
		qs = []questions.Question{}
	}
	writeJSON(w, http.StatusOK, qs)
}

// GET /admin/api/generated?ders=&konu= — üretilmiş ancak kullanılmamış sorular
func (s *Server) handleAdminGenerated(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Refresh(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	used, err := s.tstSvc.UsedIDs()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	q := r.URL.Query()
	qs := s.store.Questions(questions.SourceGenerated, q.Get("ders"), q.Get("konu"))
	out := make([]questions.Question, 0, len(qs))
	for _, q := range qs {
		if !used[q.ID] {
			out = append(out, q)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /admin/api/uretim — {kaynak_kimlik, ders, konu, adet} AI ile benzer soru üretir
func (s *Server) handleAdminUretim(w http.ResponseWriter, r *http.Request) {
	var body struct {
		KaynakKimlik string `json:"kaynak_kimlik"`
		Ders         string `json:"ders"`
		Konu         string `json:"konu"`
		Adet         int    `json:"adet"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "geçersiz JSON")
		return
	}
	if body.KaynakKimlik == "" {
		body.KaynakKimlik = "auto"
	}
	if body.Adet < 1 || body.Adet > 10 {
		body.Adet = 1
	}

	srcQ, ok := s.store.QuestionByID(body.KaynakKimlik)
	if !ok {
		writeError(w, http.StatusBadRequest, "kaynak soru bulunamadı")
		return
	}

	newQs, err := s.algo.Generate(r.Context(), srcQ, body.Ders, body.Konu, body.Adet)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, newQs)
}

// GET /admin/api/testler — mevcut testler
func (s *Server) handleAdminTestler(w http.ResponseWriter, r *http.Request) {
	list := s.tstSvc.ListDev()
	if s.pool != nil {
		testsFromDB, err := s.tstSvc.ListRemote(r.Context(), s.pool)
		if err == nil {
			list = append(list, testsFromDB...)
		}
	}
	if list == nil {
		list = []tests.Test{}
	}
	writeJSON(w, http.StatusOK, list)
}

// POST /admin/api/testler — {tip: quiz|deneme, isim, ders, konu}
func (s *Server) handleAdminTestOlustur(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Tip  string `json:"tip"`
		Isim string `json:"isim"`
		Ders string `json:"ders"`
		Konu string `json:"konu"`
		Adet *int   `json:"adet"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "geçersiz JSON")
		return
	}
	if body.Isim == "" {
		writeError(w, http.StatusBadRequest, "isim gerekli")
		return
	}

	var t *tests.Test
	switch body.Tip {
	case "quiz":
		adet := 15
		if body.Adet != nil {
			adet = *body.Adet
		}
		body.Ders = questions.Slugify(body.Ders)
		body.Konu = questions.NormalizeKonu(body.Konu)
		_, ids, err := s.tstSvc.PickQuiz(body.Ders, body.Konu, adet)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		t = &tests.Test{Isim: body.Isim, Type: "quiz", Ders: body.Ders, Konu: body.Konu, QuestionIDs: ids, DurationMin: 0}
	case "deneme":
		_, ids, err := s.tstSvc.PickDeneme()
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		t = &tests.Test{Isim: body.Isim, Type: "deneme", QuestionIDs: ids, DurationMin: 0}
	default:
		writeError(w, http.StatusBadRequest, "tip quiz veya deneme olmalı")
		return
	}

	if err := s.tstSvc.Save(t, ""); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, t)
}
