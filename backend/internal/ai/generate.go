package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Question, AI'dan üretilen sorunun şemasıdır. id backend tarafında atanır.
type Question struct {
	Soru       string `json:"soru"`
	A          string `json:"a"`
	B          string `json:"b"`
	C          string `json:"c"`
	D          string `json:"d"`
	E          string `json:"e"`
	DogruCevap string `json:"dogrucevap"`
}

// GenerateSimilar, kaynak çıkmış sorudan benzer sorular üretir.
// kaynak: kaynak sorunun tam metni (id, ders, konu, şıklar dahil).
func (c *Client) GenerateSimilar(ctx context.Context, kaynakSoru string, ders, konu string, adet int) ([]Question, error) {
	prompt := `Sen KPSS (Lisans) sınav soru yazarısın. Sana verilen "Kaynak Soru" ile aynı konuda, aynı zorlukta ve aynı tarzda SORU üreteceksin.

Kurallar:
- Tamamen yeni, kaynağın birebir kopyası olmayan sorular yaz.
- Konu: %s / %s
- Her sorunun 5 şıkkı olmalı (a, b, c, d, e) ve sadece BİR doğru cevap.
- dogrucevap, doğru şıkkın harfi olmalı (A, B, C, D, E).
- Şıkların içeriği ile dogrucevap TUTARLI olmalı (yanlış işaretleme yok).
- Çıktı SADECE JSON dizisi olmalı, başka hiçbir metin olmamalı.

Çıktı biçimi:
[
  {"soru": "...", "a": "...", "b": "...", "c": "...", "d": "...", "e": "...", "dogrucevap": "B"},
  ...
]

Kaynak Soru:
%s

` + fmt.Sprintf("%d adet soru üret.", adet)

	fullPrompt := fmt.Sprintf(prompt, ders, konu, kaynakSoru, adet)

	raw, err := c.GenerateJSON(ctx, fullPrompt)
	if err != nil {
		return nil, err
	}

	// Bazen AI çıktıya ```json ... ``` ekler — temizle.
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var qs []Question
	if err := json.Unmarshal([]byte(raw), &qs); err != nil {
		return nil, fmt.Errorf("AI çıktısı JSON değil: %w\nHam çıktı: %.500s", err, raw)
	}
	if len(qs) == 0 {
		return nil, fmt.Errorf("AI hiç soru üretmedi")
	}
	if len(qs) > adet {
		qs = qs[:adet]
	}
	return qs, nil
}
