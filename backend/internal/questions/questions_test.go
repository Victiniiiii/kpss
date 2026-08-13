package questions

import (
	"os"
	"path/filepath"
	"testing"
)

func TestComputeNet(t *testing.T) {
	cases := []struct {
		name    string
		doğru   int
		yanli   int
		wantRel float64
	}{
		{"hepsi dogru", 4, 0, 4.0},
		{"4 dogru 4 yanlis", 4, 4, 3.0}, // 4 - 4/4 = 3
		{"2 yanlis 1 bos", 0, 2, -0.5},
		{"parcali", 7, 3, 6.25}, // 7 - 0.75
	}
	for _, tc := range cases {
		got := ComputeNet(tc.doğru, tc.yanli)
		if got != tc.wantRel {
			t.Errorf("%s: ComputeNet(%d,%d)=%v, beklenen %v", tc.name, tc.doğru, tc.yanli, got, tc.wantRel)
		}
	}
}

func TestSlugifyKeepsUnderscore(t *testing.T) {
	if got := Slugify("paragrafta_anlam"); got != "paragrafta_anlam" {
		t.Errorf("Slugify underscore eklememeli: %q", got)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestStoreLoadAndTopics(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "cikmis", "tarih", "kurtulus_savasi.json"),
		`[{"id":"k1","soru":"S","a":"1","b":"2","c":"3","d":"4","e":"5","dogrucevap":"B"}]`)
	writeFile(t, filepath.Join(root, "cikmis", "turkce", "paragrafta_anlam.json"),
		`[{"id":"t1","soru":"S","a":"1","b":"2","c":"3","d":"4","e":"5","dogrucevap":"A"}]`)
	writeFile(t, filepath.Join(root, "generated", "turkce", "paragrafta_anlam.json"),
		`[{"id":"g1","soru":"S","a":"1","b":"2","c":"3","d":"4","e":"5","dogrucevap":"C"}]`)

	st, err := NewStore(root)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	topics := st.Topics()
	if len(topics) != 2 {
		t.Fatalf("beklenen 2 konu, var: %d", len(topics))
	}
	for _, tp := range topics {
		switch tp.Ders + "/" + tp.Konu {
		case "turkce/paragrafta_anlam":
			if tp.CikmisCount != 1 || tp.GeneratedCount != 1 {
				t.Errorf("turkce sayıları yanlış: %+v", tp)
			}
		case "tarih/kurtulus_savasi":
			if tp.CikmisCount != 1 {
				t.Errorf("tarih sayısı yanlış: %+v", tp)
			}
		default:
			t.Errorf("beklenmeyen konu: %s", tp.Ders+"/"+tp.Konu)
		}
	}

	qs := st.Questions(SourceCikmis, "turkce", "paragrafta_anlam")
	if len(qs) != 1 || qs[0].ID != "t1" {
		t.Errorf("filtreli soru yanlış: %+v", qs)
	}

	q, ok := st.QuestionByID("g1")
	if !ok || q.Kaynak != SourceGenerated {
		t.Errorf("QuestionByID yanlış: %+v", q)
	}
}

func TestStoreSkipsInvalid(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "cikmis", "tarih", "osmanli_tarihi.json"),
		`[
			{"id":"a1","soru":"S","a":"1","b":"2","c":"3","d":"4","e":"5","dogrucevap":"A"},
			{"id":"a2","soru":"","a":"1","b":"2","c":"3","d":"4","e":"5","dogrucevap":"A"},
			{"id":"a1","soru":"S","a":"1","b":"2","c":"3","d":"4","e":"5","dogrucevap":"B"}
		]`)

	st, err := NewStore(root)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	qs := st.Questions("", "", "")
	if len(qs) != 1 || qs[0].ID != "a1" || qs[0].DogruCevap != "A" {
		t.Errorf("geçersiz/çift kayıtlar atlanmamış: %+v", qs)
	}
}

func TestLoadDistribution(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dagilim.csv")
	content := "Ders\tKonu\tSoru Adedi\nTürkçe\tParagrafta Anlam\t6\nTarih\tKurtuluş Savaşı\t5\n"
	os.WriteFile(path, []byte(content), 0o644)

	dist, err := LoadDistribution(path)
	if err != nil {
		t.Fatalf("LoadDistribution: %v", err)
	}
	if len(dist) != 2 {
		t.Fatalf("beklenen 2 satır, var: %d", len(dist))
	}
	if dist[0].Adet != 6 || dist[0].Ders != "Türkçe" {
		t.Errorf("satır yanlış: %+v", dist[0])
	}
	if Slugify(dist[0].Konu) != "paragrafta_anlam" {
		t.Errorf("slugify yanlış: %s", Slugify(dist[0].Konu))
	}
	if Slugify(dist[1].Konu) != "kurtulus_savasi" {
		t.Errorf("slugify kurtulus yanlış: %s", Slugify(dist[1].Konu))
	}
}
