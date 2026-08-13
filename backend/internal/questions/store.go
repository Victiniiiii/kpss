package questions

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Store, questions/ klasöründeki JSON dosyalarını diskten okur, doğrular ve
// hafızada indeksler. Dosya değişiklikleri Refresh ile algılanır.
type Store struct {
	root string
	mu   sync.RWMutex

	byID   map[string]Question
	topics []Topic
	fp     string // son bilinen fingerprint
}

func NewStore(root string) (*Store, error) {
	s := &Store{root: root, byID: map[string]Question{}}
	if err := s.Refresh(); err != nil {
		return nil, err
	}
	return s, nil
}

// Refresh, dosya sistemi fingerprint'ini kontrol eder; değiştiyse yeniden yükler.
func (s *Store) Refresh() error {
	fp, err := s.fingerprint()
	if err != nil {
		return fmt.Errorf("fingerprint: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if fp == s.fp {
		return nil
	}

	byID := map[string]Question{}
	topics := map[string]*Topic{}

	for _, src := range []Source{SourceCikmis, SourceGenerated} {
		base := filepath.Join(s.root, string(src))
		dersDirs, err := os.ReadDir(base)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("okuma %s: %w", base, err)
		}

		for _, dersDir := range dersDirs {
			if !dersDir.IsDir() {
				continue
			}
			ders := dersDir.Name()
			konuFiles, err := os.ReadDir(filepath.Join(base, ders))
			if err != nil {
				return err
			}

			for _, f := range konuFiles {
				if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
					continue
				}
				konu := strings.TrimSuffix(f.Name(), ".json")
				path := filepath.Join(base, ders, f.Name())

				raw, err := os.ReadFile(path)
				if err != nil {
					return err
				}

				var items []Question
				if err := json.Unmarshal(raw, &items); err != nil {
					return fmt.Errorf("%s geçersiz JSON: %w", path, err)
				}

				key := ders + "\x00" + konu
				if topics[key] == nil {
					topics[key] = &Topic{Ders: ders, Konu: konu}
				}

				for _, q := range items {
					if err := validate(q); err != nil {
						log.Printf("uyari: %s atlandı (%s): %v", q.ID, path, err)
						continue
					}
					q.Ders = ders
					q.Konu = konu
					q.Kaynak = src

					if prev, dup := byID[q.ID]; dup {
						log.Printf("uyari: çift ID %q (%s, %s) atlandı", q.ID, path, prev.ID)
						continue
					}
					byID[q.ID] = q
					if src == SourceCikmis {
						topics[key].CikmisCount++
					} else {
						topics[key].GeneratedCount++
					}
				}
			}
		}
	}

	topicList := make([]Topic, 0, len(topics))
	for _, t := range topics {
		topicList = append(topicList, *t)
	}
	sort.Slice(topicList, func(i, j int) bool {
		if topicList[i].Ders == topicList[j].Ders {
			return topicList[i].Konu < topicList[j].Konu
		}
		return topicList[i].Ders < topicList[j].Ders
	})

	s.byID = byID
	s.topics = topicList
	s.fp = fp
	log.Printf("soru indeksi güncellendi: %d soru, %d konu", len(byID), len(topicList))
	return nil
}

func validate(q Question) error {
	if q.ID == "" {
		return fmt.Errorf("id boş")
	}
	if q.Soru == "" {
		return fmt.Errorf("soru boş")
	}
	for _, opt := range []string{q.A, q.B, q.C, q.D, q.E} {
		if opt == "" {
			return fmt.Errorf("şık boş")
		}
	}
	if !strings.Contains("ABCDE", strings.ToUpper(q.DogruCevap)) {
		return fmt.Errorf("dogrucevap %q geçersiz (A-E beklenir)", q.DogruCevap)
	}
	return nil
}

// Topics, ders/konu bazında soru sayısı özetini döner.
func (s *Store) Topics() []Topic {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Topic, len(s.topics))
	copy(out, s.topics)
	return out
}

// Questions, opsiyonel filtrelerle soruları döner.
func (s *Store) Questions(kaynak Source, ders, konu string) []Question {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Question, 0, len(s.byID))
	for _, q := range s.byID {
		if kaynak != "" && q.Kaynak != kaynak {
			continue
		}
		if ders != "" && q.Ders != ders {
			continue
		}
		if konu != "" && q.Konu != konu {
			continue
		}
		out = append(out, q)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// QuestionByID, id ile soruyu döner.
func (s *Store) QuestionByID(id string) (Question, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q, ok := s.byID[id]
	return q, ok
}

func (s *Store) fingerprint() (string, error) {
	h := sha256.New()
	err := filepath.Walk(s.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".json") {
			return nil
		}
		h.Write([]byte(fmt.Sprintf("%s|%d|%d\n", path, info.Size(), info.ModTime().UnixNano())))
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
