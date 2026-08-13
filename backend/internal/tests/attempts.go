package tests

import (
	"context"
	"fmt"
	"net/url"
	"sort"

	"kpss/backend/internal/questions"
)

// Attempt, çözüm sonuçlarının attempts tablosunadaki şemasıdır.
type Attempt struct {
	TestID      string  `json:"test_id"`
	Answers     string  `json:"answers"` // "ddyyddbb" (d=doğru, y=yanlış, b=boş)
	Correct     int     `json:"correct"`
	Wrong       int     `json:"wrong"`
	Blank       int     `json:"blank"`
	Net         float64 `json:"net"`
	DurationSec int     `json:"duration_sec"`
	TestIsim    string  `json:"test_isim,omitempty"`
	CreatedAt   string  `json:"created_at,omitempty"`
}

// SaveAttempt, kullanıcının çözüm sonucunu Supabase attempts tablosuna yazar.
// Dev modda (sb yok) lokal kayda destek yoktur; sessizce geçer.
func (s *Service) SaveAttempt(ctx context.Context, userID string, a Attempt) error {
	if s.sb == nil {
		return fmt.Errorf("Supabase yapılandırılmadı; attempt kaydedilemedi")
	}

	type sbInsert struct {
		UserID      string  `json:"user_id"`
		TestID      string  `json:"test_id"`
		Answers     string  `json:"answers"`
		Correct     int     `json:"correct"`
		Wrong       int     `json:"wrong"`
		Blank       int     `json:"blank"`
		Net         float64 `json:"net"`
		DurationSec int     `json:"duration_sec"`
	}
	var out []any
	row := sbInsert{
		UserID:      userID,
		TestID:      a.TestID,
		Answers:     a.Answers,
		Correct:     a.Correct,
		Wrong:       a.Wrong,
		Blank:       a.Blank,
		Net:         a.Net,
		DurationSec: a.DurationSec,
	}
	return s.sb.Insert("attempts", row, &out)
}

// KonuAnaliz, kullanıcının tüm attemptlarını okuyup soru bazında ders/konu
// istatistiği üretir. answers string'i question_ids ile aynı sırada olduğu varsayılır.
type KonuAnaliz struct {
	Ders  string  `json:"ders"`
	Konu  string  `json:"konu"`
	Dogru int     `json:"dogru"`
	Yanli int     `json:"yanlis"`
	Bos   int     `json:"bos"`
	Net   float64 `json:"net"`
}

// UserAnaliz, kullanıcının attempt geçmişini konu konu özetler.
func (s *Service) UserAnaliz(ctx context.Context, userID string) ([]KonuAnaliz, error) {
	if s.sb == nil {
		return nil, fmt.Errorf("Supabase yapılandırılmadı")
	}

	// Attempts + test isimleri (join elle: test'leri ayrı çekiyoruz)
	var attempts []Attempt
	q := "select=test_id,answers,correct,wrong,blank,net,duration_sec,created_at&user_id=eq." + url.QueryEscape(userID) + "&order=created_at.desc&limit=500"
	if err := s.sb.Select("attempts", q, &attempts); err != nil {
		return nil, fmt.Errorf("attempts okunamadı: %w", err)
	}

	// Test başına soru listelerini topla
	testsByID := map[string]Test{}
	for _, a := range attempts {
		if _, ok := testsByID[a.TestID]; ok {
			continue
		}
		var rows []Test
		if err := s.sb.Select("tests", "select=id,isim,question_ids&id=eq."+url.QueryEscape(a.TestID), &rows); err != nil {
			continue
		}
		if len(rows) == 1 {
			testsByID[a.TestID] = rows[0]
		}
	}

	// Konu bazında topla: answers karakteri, test.question_ids sırasıyla eşleşir.
	agg := map[string]*KonuAnaliz{}
	order := []string{}

	for _, a := range attempts {
		t, ok := testsByID[a.TestID]
		if !ok {
			continue
		}
		ids := t.QuestionIDs
		for i := 0; i < len(a.Answers) && i < len(ids); i++ {
			q, found := s.store.QuestionByID(ids[i])
			if !found {
				continue
			}
			key := q.Ders + "\x00" + q.Konu
			ka, exists := agg[key]
			if !exists {
				ka = &KonuAnaliz{Ders: q.Ders, Konu: q.Konu}
				agg[key] = ka
				order = append(order, key)
			}
			switch a.Answers[i] {
			case 'd':
				ka.Dogru++
			case 'y':
				ka.Yanli++
			case 'b':
				ka.Bos++
			}
		}
	}

	out := make([]KonuAnaliz, 0, len(order))
	for _, key := range order {
		ka := agg[key]
		ka.Net = questions.ComputeNet(ka.Dogru, ka.Yanli)
		out = append(out, *ka)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Ders == out[j].Ders {
			return out[i].Konu < out[j].Konu
		}
		return out[i].Ders < out[j].Ders
	})
	return out, nil
}

// AttemptsList, kullanıcının son attemptlarını (test ismiyle) döner.
func (s *Service) AttemptsList(ctx context.Context, userID string) ([]Attempt, error) {
	if s.sb == nil {
		return nil, fmt.Errorf("Supabase yapılandırılmadı")
	}
	var attempts []Attempt
	q := "select=test_id,answers,correct,wrong,blank,net,duration_sec,created_at&user_id=eq." + url.QueryEscape(userID) + "&order=created_at.desc&limit=100"
	if err := s.sb.Select("attempts", q, &attempts); err != nil {
		return nil, err
	}
	for i := range attempts {
		var rows []struct {
			Isim string `json:"isim"`
		}
		if err := s.sb.Select("tests", "select=isim&id=eq."+url.QueryEscape(attempts[i].TestID), &rows); err == nil && len(rows) == 1 {
			attempts[i].TestIsim = rows[0].Isim
		}
	}
	return attempts, nil
}
