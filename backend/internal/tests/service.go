package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kpss/backend/internal/questions"
	"kpss/backend/internal/supabase"
)

// Test, tests tablosu ve dev-tests.json için ortak şemadır.
type Test struct {
	ID          string   `json:"id"`
	Isim        string   `json:"isim"`
	Type        string   `json:"type"` // quiz | deneme
	Ders        string   `json:"ders"`
	Konu        string   `json:"konu,omitempty"` // quiz için karma? kullanılmıyor; deneme için boş
	QuestionIDs []string `json:"question_ids"`
	DurationMin int      `json:"duration_min"`
}

// Service, test oluşturma + tek-kullanım kilidini yönetir.
type Service struct {
	store   *questions.Store
	sb      *supabase.Client // nil olabilir (Supabase'siz local mod)
	devFile string           // web/src/data/dev-tests.json yolu
	csvPath string           // sorudagilimi.csv
}

func NewService(store *questions.Store, sb *supabase.Client, devFile, csvPath string) *Service {
	return &Service{store: store, sb: sb, devFile: devFile, csvPath: csvPath}
}

// SBSelect, Supabase REST sorgusunu doğrudan service_role ile çalıştırır
// (RLS bypass — admin yetki kontrolleri için). sb nil ise hata döner.
func (s *Service) SBSelect(table, query string, out any) error {
	if s.sb == nil {
		return fmt.Errorf("Supabase yapılandırılmadı")
	}
	return s.sb.Select(table, query, out)
}

// UsedIDs, tüm öğelerden kullanılmış soru id'lerini toplar.
func (s *Service) UsedIDs() (map[string]bool, error) {
	used := map[string]bool{}

	if s.sb != nil {
		var rows []struct {
			QuestionIDs []string `json:"question_ids"`
		}
		if err := s.sb.Select("tests", "select=question_ids", &rows); err != nil {
			return nil, fmt.Errorf("testler okunamadı: %w", err)
		}
		for _, r := range rows {
			for _, id := range r.QuestionIDs {
				used[id] = true
			}
		}
	}

	// Lokal yedek: dev-tests.json
	if raw, err := os.ReadFile(s.devFile); err == nil {
		var dev []Test
		if err := json.Unmarshal(raw, &dev); err == nil {
			for _, t := range dev {
				for _, id := range t.QuestionIDs {
					used[id] = true
				}
			}
		}
	}

	return used, nil
}

// PickQuiz, konu için kullanılmamış generated sorulardan en fazla adet seçer.
func (s *Service) PickQuiz(ders, konu string, adet int) ([]questions.Question, []string, error) {
	pool := s.store.GeneratedByKonu(ders, konu)
	used, err := s.UsedIDs()
	if err != nil {
		return nil, nil, err
	}

	var avail []questions.Question
	for _, q := range pool {
		if !used[q.ID] {
			avail = append(avail, q)
		}
	}

	if len(avail) < adet {
		return nil, availIDs(avail), fmt.Errorf("%s/%s için kullanılmamış %d soru var, %d gerekli", ders, konu, len(avail), adet)
	}

	// Deterministik seçim (sıralı) — tek admin için yeterli, karıştırma gerekmez.
	sort.Slice(avail, func(i, j int) bool { return avail[i].ID < avail[j].ID })
	picked := avail[:adet]
	return picked, availIDs(picked), nil
}

// PickDeneme, sorudagilimi.csv'deki dağılıma göre her konudan kullanılmamış soruları toplar.
func (s *Service) PickDeneme() ([]questions.Question, []string, error) {
	dist, err := questions.LoadDistribution(s.csvPath)
	if err != nil {
		return nil, nil, err
	}

	used, err := s.UsedIDs()
	if err != nil {
		return nil, nil, err
	}

	var picked []questions.Question
	var ids []string
	for _, d := range dist {
		ders := questions.Slugify(d.Ders)
		konu := questions.NormalizeKonu(d.Konu)

		avail := s.store.GeneratedByKonu(ders, konu)
		var free []questions.Question
		for _, q := range avail {
			if !used[q.ID] {
				free = append(free, q)
			}
		}

		if len(free) < d.Adet {
			return nil, ids, fmt.Errorf("%s/%s için kullanılmamış %d soru var, %d gerekli", ders, konu, len(free), d.Adet)
		}

		sort.Slice(free, func(i, j int) bool { return free[i].ID < free[j].ID })
		picked = append(picked, free[:d.Adet]...)
		for _, q := range free[:d.Adet] {
			ids = append(ids, q.ID)
		}
	}

	return picked, ids, nil
}

// Save, testi kaydeder (Supabase varsa oraya, her durumda dev-tests.json'a).
func (s *Service) Save(t *Test, createdBy string) error {
	t.QuestionIDs = normalizeIDs(t.QuestionIDs)
	if len(t.QuestionIDs) == 0 {
		return fmt.Errorf("testte soru yok")
	}

	if s.sb != nil {
		if err := s.saveToSupabase(t, createdBy); err != nil {
			return err
		}
	} else {
		t.ID = "dev-" + fmt.Sprintf("%d", time.Now().UnixNano())
	}

	return s.saveToDevFile(t)
}

// saveToDevFile, dev-tests.json'a testi ekler (mevcut listeden id çakışmasını önler).
func (s *Service) saveToDevFile(t *Test) error {
	dev := s.ListDev()
	for i := range dev {
		if dev[i].ID == t.ID {
			dev[i] = *t
			goto write
		}
	}
	dev = append(dev, *t)

write:
	data, err := json.MarshalIndent(dev, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(s.devFile, data, 0o644)
}

func (s *Service) saveToSupabase(t *Test, createdBy string) error {
	type sbInsert struct {
		Isim        string   `json:"isim"`
		Type        string   `json:"type"`
		Ders        string   `json:"ders"`
		Konu        *string  `json:"konu"`
		QuestionIDs []string `json:"question_ids"`
		Published   bool     `json:"published"` // tüm testler otomatik yayınlanır
		CreatedBy   *string  `json:"created_by,omitempty"`
	}

	row := sbInsert{
		Isim:        t.Isim,
		Type:        t.Type,
		Ders:        t.Ders,
		QuestionIDs: t.QuestionIDs,
		Published:   true,
	}
	if t.Konu != "" {
		row.Konu = &t.Konu
	}
	if createdBy != "" {
		row.CreatedBy = &createdBy
	}

	var out []struct {
		ID string `json:"id"`
	}
	if err := s.sb.Insert("tests", row, &out); err != nil {
		return err
	}
	if len(out) > 0 {
		t.ID = out[0].ID
	}
	return nil
}

// Delete, testi Supabase'ten ve dev-tests.json'dan kaldırır.
// Supabase yoksa yalnızca lokal dev-tests.json güncellenir.
func (s *Service) Delete(id string) error {
	if s.sb != nil {
		if err := s.sb.Delete("tests", "id=eq."+id); err != nil {
			return err
		}
	}

	dev := s.ListDev()
	out := make([]Test, 0, len(dev))
	for _, t := range dev {
		if t.ID == id {
			continue
		}
		out = append(out, t)
	}
	data, err := json.MarshalIndent(out, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(s.devFile, data, 0o644)
}

// ListAll, lokal dev-tests.json içeriğini döner (Supabase bilgisi olmadan).
func (s *Service) ListDev() []Test {
	raw, err := os.ReadFile(s.devFile)
	if err != nil {
		return nil
	}
	var list []Test
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil
	}
	return list
}

// ListRemote, doğrudan DB üzerinden testleri okur (Supabase CLI dışında, lokal araç).
func (s *Service) ListRemote(ctx context.Context, pool *pgxpool.Pool) ([]Test, error) {
	rows, err := pool.Query(ctx, `select id, isim, type, ders, coalesce(konu,''), question_ids, duration_min from public.tests order by created_at desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Test
	for rows.Next() {
		var t Test
		var qids []byte
		if err := rows.Scan(&t.ID, &t.Isim, &t.Type, &t.Ders, &t.Konu, &qids, &t.DurationMin); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(qids, &t.QuestionIDs)
		list = append(list, t)
	}
	return list, rows.Err()
}

func normalizeIDs(ids []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func availIDs(qs []questions.Question) []string {
	out := make([]string, len(qs))
	for i, q := range qs {
		out[i] = q.ID
	}
	return out
}
