package algo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"kpss/backend/internal/ai"
	"kpss/backend/internal/questions"
)

// Service, AI ile benzer soru üretir ve doğrular, kaynak görevi görür.
type Service struct {
	client *ai.Client
	store  *questions.Store
}

func New(client *ai.Client, store *questions.Store) *Service {
	return &Service{client: client, store: store}
}

// Generate, kaynak sorudan benzer sorular üretir ve generated klasörüne yazar.
// ders/konu slug biçiminde beklenir.
func (s *Service) Generate(ctx context.Context, src questions.Question, ders, konu string, adet int) ([]questions.Question, error) {
	draft, err := s.GenerateDraft(ctx, src, ders, konu, adet)
	if err != nil {
		return nil, err
	}
	return s.store.AppendGenerated(draft[0].Ders, draft[0].Konu, draft)
}

// GenerateDraft, kaynak sorudan benzer sorular üretir; id atar ancak diske
// YAZMAZ. Admin, taslakları kabul/red edip kaydete karar verir.
// ders/konu slug biçiminde beklenir.
func (s *Service) GenerateDraft(ctx context.Context, src questions.Question, ders, konu string, adet int) ([]questions.Question, error) {
	// ders/konu boşsa kaynaktan türet
	if ders == "" {
		ders = src.Ders
	}
	if konu == "" {
		konu = src.Konu
	}

	srcText := ""
	if src.Soru != "" {
		srcText = fmt.Sprintf("[%s/%s] %s\nA) %s\nB) %s\nC) %s\nD) %s\nE) %s\nDoğru: %s",
			src.ID, src.Konu, src.Soru, src.A, src.B, src.C, src.D, src.E, src.DogruCevap)
	}

	items, err := s.client.GenerateSimilar(ctx, srcText, ders, konu, adet)
	if err != nil {
		return nil, err
	}

	now := time.Now().UnixNano()
	qs := make([]questions.Question, 0, len(items))
	for i, it := range items {
		// doğrula
		it.DogruCevap = strings.ToUpper(strings.TrimSpace(it.DogruCevap))
		q := questions.Question{
			ID:         fmt.Sprintf("gen-%s-%s-%d", ders, konu, now+int64(i)), // benzersiz, zaman damgalı
			Soru:       it.Soru,
			A:          it.A,
			B:          it.B,
			C:          it.C,
			D:          it.D,
			E:          it.E,
			DogruCevap: it.DogruCevap,
			Ders:       ders,
			Konu:       konu,
			Kaynak:     questions.SourceGenerated,
		}
		if err := validateGenerated(q); err != nil {
			return nil, fmt.Errorf("AI %d. soruyu geçersiz üretti: %w", i+1, err)
		}
		qs = append(qs, q)
	}

	return qs, nil
}

func validateGenerated(q questions.Question) error {
	if q.Soru == "" {
		return fmt.Errorf("soru boş")
	}
	for _, opt := range []string{q.A, q.B, q.C, q.D, q.E} {
		if opt == "" {
			return fmt.Errorf("şık boş")
		}
	}
	if !strings.Contains("ABCDE", q.DogruCevap) {
		return fmt.Errorf("dogrucevap %q geçersiz", q.DogruCevap)
	}
	// dogrucevap seçenek içerikleriyle tutarlı olmalı (isteğe bağlı ilkel kontrol)
	return nil
}

// EnsureValidID, id çakışması olmaması için kontrol eder.
func (s *Service) EnsureValidID(id string) bool {
	return !s.store.Exists(id)
}

// MarshalJSON yardımcı (ileride özet görünüm için).
func Summarize(q questions.Question) string {
	b, _ := json.Marshal(map[string]string{
		"id": q.ID, "ders": q.Ders, "konu": q.Konu, "soru": q.Soru,
	})
	return string(b)
}
