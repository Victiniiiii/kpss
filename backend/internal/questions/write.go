package questions

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AppendGenerated, generated/<ders>/<konu>.json dosyasına soruları ekler.
// Dosya yoksa oluşturur. ders/konu slug biçiminde beklenir.
func (s *Store) AppendGenerated(ders, konu string, qs []Question) ([]Question, error) {
	if len(qs) == 0 {
		return nil, fmt.Errorf("eklenecek soru yok")
	}

	dir := filepath.Join(s.root, string(SourceGenerated), ders)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("klasör oluşturulamadı: %w", err)
	}

	path := filepath.Join(dir, konu+".json")
	var existing []Question
	if raw, err := os.ReadFile(path); err == nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, &existing); err != nil {
			return nil, fmt.Errorf("mevcut dosya bozuk: %w", err)
		}
	}

	existingIDs := map[string]bool{}
	for _, q := range existing {
		existingIDs[q.ID] = true
	}

	var added []Question
	for _, q := range qs {
		if q.ID == "" || existingIDs[q.ID] {
			continue
		}
		q.Ders = ders
		q.Konu = konu
		q.Kaynak = SourceGenerated
		existing = append(existing, q)
		existingIDs[q.ID] = true
		added = append(added, q)
	}

	data, err := json.MarshalIndent(existing, "", "\t")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return nil, err
	}

	return added, s.Refresh()
}

// GeneratedByKonu, ders+konu için üretilmiş soruları döner (sırasız).
func (s *Store) GeneratedByKonu(ders, konu string) []Question {
	return s.Questions(SourceGenerated, ders, konu)
}

// Tüm ders/konu slug'larını döner (map: ders -> set(konu)).
func (s *Store) KonuSlugs() map[string]map[string]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[string]map[string]bool{}
	for _, t := range s.topics {
		if out[t.Ders] == nil {
			out[t.Ders] = map[string]bool{}
		}
		out[t.Ders][t.Konu] = true
	}
	return out
}

// Exists, verilen id'nin yüklü indekste olup olmadığını söyler.
func (s *Store) Exists(id string) bool {
	_, ok := s.QuestionByID(id)
	return ok
}

// NormalizeKonu, CSV'deki görünen konu adını slug'a çevirir.
func NormalizeKonu(konu string) string {
	return Slugify(strings.TrimSpace(konu))
}
