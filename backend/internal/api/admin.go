package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"kpss/backend/internal/auth"
	"kpss/backend/internal/questions"
	"kpss/backend/internal/tests"
)

// adminAuth, /admin rotaları için Supabase JWT + is_admin kontrolü:
// - Dev modda (ADMIN_DEV_MODE=true) auth kapalı.
// - Değilse JWT doğrulanır ve üyenin profiles.is_admin=true olması gerekir.
func (s *Server) adminAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.AdminDevMode {
			next.ServeHTTP(w, r)
			return
		}
		if s.cfg.SupabaseJWTSecret == "" {
			writeError(w, http.StatusUnauthorized, "admin auth yapılandırılmadı")
			return
		}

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

		if !s.isAdmin(r, userID) {
			writeError(w, http.StatusForbidden, "yönetici yetkisi gerekli")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// isAdmin, profile kaydından is_admin bayrağını okur (RLS bypass: service role).
func (s *Server) isAdmin(r *http.Request, userID string) bool {
	var rows []struct {
		IsAdmin bool `json:"is_admin"`
	}
	err := s.tstSvc.SBSelect("profiles", "select=is_admin&id=eq."+userID, &rows)
	if err != nil || len(rows) == 0 {
		return false
	}
	return rows[0].IsAdmin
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

// POST /admin/api/uretim — {ders, konu, adet} AI ile benzer soru üretir.
// Kaynak soru isteğe bağlıdır; boşsa o konunun ilk çıkmış sorusu otomatik
// referans alınır (çıkmış yoksa kaynaksız üretim). Sonuç TASLAKTIR, diske yazılmaz.
func (s *Server) handleAdminUretim(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Ders string `json:"ders"`
		Konu string `json:"konu"`
		Adet int    `json:"adet"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "geçersiz JSON")
		return
	}
	if body.Ders == "" || body.Konu == "" {
		writeError(w, http.StatusBadRequest, "ders ve konu gerekli")
		return
	}
	if body.Adet < 1 || body.Adet > 10 {
		body.Adet = 1
	}

	if err := s.store.Refresh(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Kaynak referans: konunun ilk çıkmış sorusu (varsa).
	srcQ, _ := s.firstCikmis(r, body.Ders, body.Konu)

	draft, err := s.algo.GenerateDraft(r.Context(), srcQ, body.Ders, body.Konu, body.Adet)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, draft)
}

// firstCikmis, ders/konu için ilk çıkmış soruyu döner; yoksa boş Question.
func (s *Server) firstCikmis(_ *http.Request, ders, konu string) (questions.Question, bool) {
	qs := s.store.Questions(questions.SourceCikmis, ders, konu)
	if len(qs) == 0 {
		return questions.Question{}, false
	}
	return qs[0], true
}

// POST /admin/api/uretim/kaydet — kabul edilen taslakları diske yazar.
// Body: {ders, konu, sorular: [{id, soru, a-e, dogrucevap}]}
func (s *Server) handleAdminUretimKaydet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Ders    string               `json:"ders"`
		Konu    string               `json:"konu"`
		Sorular []questions.Question `json:"sorular"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "geçersiz JSON")
		return
	}
	if body.Ders == "" || body.Konu == "" {
		writeError(w, http.StatusBadRequest, "ders ve konu gerekli")
		return
	}
	if len(body.Sorular) == 0 {
		writeError(w, http.StatusBadRequest, "kabul edilen soru yok")
		return
	}

	if err := s.store.Refresh(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	added, err := s.store.AppendGenerated(body.Ders, body.Konu, body.Sorular)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, added)
}

// GET /admin/api/konu-istatistik?ders=&konu= — kullanılmamış generated sayısı
// ve bu konudaki mevcut test sayısı.
func (s *Server) handleAdminKonuIstatistik(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Refresh(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	q := r.URL.Query()
	ders := q.Get("ders")
	konu := q.Get("konu")

	topics := s.store.Topics()
	generated := 0
	for _, t := range topics {
		if t.Ders == ders && t.Konu == konu {
			generated = t.GeneratedCount
			break
		}
	}

	used, err := s.tstSvc.UsedIDs()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	kullanilmamis := 0
	for _, qq := range s.store.Questions(questions.SourceGenerated, ders, konu) {
		if !used[qq.ID] {
			kullanilmamis++
		}
	}

	testSayisi := 0
	for _, t := range s.tstSvc.ListDev() {
		if (t.Type == "quiz") && t.Ders == ders && t.Konu == konu {
			testSayisi++
		}
	}
	if s.pool != nil {
		if remote, err := s.tstSvc.ListRemote(r.Context(), s.pool); err == nil {
			for _, t := range remote {
				if t.Type == "quiz" && t.Ders == ders && t.Konu == konu {
					testSayisi++
				}
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ders":          ders,
		"konu":          konu,
		"generated":     generated,
		"kullanilmamis": kullanilmamis,
		"test_sayisi":   testSayisi,
	})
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

	// Kayıt hem dev-tests.json'da hem Supabase'de olabilir (Save ikisine de
	// aynı id ile yazar); id'ye göre tekleştir.
	seen := map[string]bool{}
	uniq := make([]tests.Test, 0, len(list))
	for _, t := range list {
		if t.ID == "" || seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		uniq = append(uniq, t)
	}
	if uniq == nil {
		uniq = []tests.Test{}
	}
	writeJSON(w, http.StatusOK, uniq)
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

// DELETE /admin/api/testler/{id} — testi Supabase + dev-tests.json'dan siler.
func (s *Server) handleAdminTestSil(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "id gerekli")
		return
	}

	if err := s.tstSvc.Delete(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "silindi"})
}
