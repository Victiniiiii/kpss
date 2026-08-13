# KPSS AI Çalışma Platformu — Yapılacaklar

AI destekli KPSS Lisans çalışma sitesi. React YOK — düz TypeScript + Go backend + Supabase (Auth + Postgres) + Gemini (free tier).

## Mimari Özet

- `web/` — Vite + düz TypeScript (hash-router, minimal DOM rendering, hedef bundle <100KB gzip)
- `backend/` — Go REST API (chi router, pgx, Supabase JWT doğrulama)
- `questions/` — soru havuzları (JSON dosyaları)
  - `cikmis/<ders>/<konu>.json` — çıkmış sorular (kaynak havuz, AI üretim girdisi)
  - `generated/<ders>/<konu>.json` — AI üretilen sorular (quiz/deneme sadece buradan)
- `supabase/` — şema + RLS migration'ları
- `sorudagilimi.csv` — deneme soru dağılımı (Ders, Konu, Soru Adedi)

## Kurallar

- Üyeliksiz test çözülebilir ama veritabanına KAYDEDİLMEZ.
- AI (Gemini) yalnızca `cikmis/` klasörüne bakarak benzer soru üretir → `generated/` klasörüne yazar.
- Quiz ve deneme SADECE `generated/` havuzundan soru alır.
- Bir generated soru yalnızca BİR kez kullanılabilir (quiz veya denemede), sonra kilitlenir.
- Konu quizi: konu başına sabit 15 soru.
- Deneme: `sorudagilimi.csv` dağılımına göre konu başına belirtilen adet.
- Üyeler konu bazlı doğru/yanlış/boş analizi görür; net = doğru − yanlış/4.
- Admin bayrağı `profiles.is_admin`.

## M1 — Monorepo İskeleti ✅

- [x] Klasör yapısı (backend, web, questions, supabase)
- [x] Go API iskeleti (chi + pgx + config)
- [x] Supabase şeması: `profiles` (+`is_admin`), `tests`, `attempts` + RLS + trigger
- [x] Vite + düz TS frontend iskeleti (hash-router, auth view'ları)
- [x] Giriş/Kayıt (Supabase Auth)
- [x] Health endpoint (+ DB opsiyonel, JWT doğrulama test edildi)

## M2 — Soru Altyapısı ✅

- [x] JSON loader + disk index cache (cikmis + generated)
- [x] Ders/Konu listesi endpoint'i (`GET /api/v1/konular`)
- [x] `sorudagilimi.csv` okuyucu (`GET /api/v1/deneme-dagilimi`)
- [x] Soru şeması doğrulama (id, soru, a–e, dogrucevap) + otomatik reload + unit testler
- [x] `GET /api/v1/sorular?kaynak=&ders=&konu=` filtresi

## M3 — Çözüm Deneyimi (Anonim) ✅

- [x] Konu listesi (ders bazında gruplu ana sayfa)
- [x] Çözme ekranı (timer, cevaplama, ilerleme çubuğu, önceki/sonraki)
- [x] Konu çalışması: generated yoksa cikmis'ten 15 soru (geçici fallback)
- [x] Deneme oluşturucu: CSV dağılımından (şimdilik generated yoksa boş döner)
- [x] Net hesabı (`doğru − yanlış/4`) + sonuç ekranı (doğru/yanlış/boş + cevap karşılaştırma)
- [x] Local mod: Supabase olmadan çalışıyor (auth opsiyonel, tree-shake ediliyor)

## M4 — Admin ✅

- [x] Test/deneme oluşturma paneli (lokal Go paneli: `http://localhost:8080/admin`)
- [x] Konu quizi (15 soru) + deneme (CSV dağılımı)
- [x] Tek-kullanım kilidi (kullanılmış generated soruları engelle)
- [x] AI (Gemini) benzer soru üretimi → `generated/`
- [x] AI üretilen sorular diskten `generated/<ders>/<konu>.json`'a yazılır
- [x] Testler `web/src/data/dev-tests.json`'a yazılır (Supabase hazır olduğunda `tests` tablosuna)
- [x] Frontend: testleri `dev-tests.json`'dan okuyup oynatma ekranına bağla (M4c)

## M5 — Üyelik Analizi ✅

- [x] `attempts` kaydı: `POST /api/v1/attempts` (JWT, d/y/b string'i, Supabase'e yazar)
- [x] `cevaplar` parse: answers ↔ question_ids sıralı eşleşme (test'i tests tablosundan çekip store ile soru ders/konusunu çöz)
- [x] `GET /api/v1/analiz` (konu bazlı doğru/yanlış/boş/net) + `GET /api/v1/attempts` (geçmiş)
- [x] Sonuç ekranında "Analiz için kaydet" (auth + testId varsa, net = doğru − yanlış/4)
- [x] `/analiz` görünümü (ders blokları, konu tablosu, genel özet) + ana sayfa linki
- [x] Supabase Insert `Prefer: return=representation` düzeltmesi (EOF hatası giderildi)
- [x] E2E doğrulama: gerçek Supabase kullanıcısı + test + attempt → analiz tutarlı (sonra temizlendi)
- [ ] Performans pası (yavaş cihaz optimizasyonu)
