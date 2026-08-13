# KPSS AI Çalışma Platformu

AI destekli KPSS Lisans çalışma sitesi. React yok — düz TypeScript + Go backend + Supabase (Auth + Postgres) + Gemini (free tier). Detaylı plan ve görev listesi: [`todo.md`](todo.md).

## Yapı

```
backend/     Go REST API (chi + pgx + Supabase JWT doğrulama)
web/         Vite + düz TypeScript frontend
questions/   soru havuzları: cikmis/ ve generated/ (konu başına JSON)
supabase/    şema + RLS migration'ları
sorudagilimi.csv  deneme soru dağılımı (Ders, Konu, Soru Adedi)
```

## Kurulum

### Supabase
1. supabase.com'da proje oluştur.
2. `supabase/migrations/0001_init.sql` dosyasını SQL editor'de çalıştır (profiles/tests/attempts + RLS + trigger).
3. Admin yapılacak hesabın kaydını yap, sonra şunu çalıştır:
   ```sql
   update public.profiles set is_admin = true where email = 'senin@eposta.com';
   ```

> **Local mod:** Supabase olmadan da çalışır. `SUPABASE_*` env'leri boş bırakılırsa
> giriş/kayıt ve istatistik kapalı olur, anonim çözüm tamamen kullanılabilir.

### Backend
```bash
cd backend
cp .env.example .env   # SUPABASE_URL, SUPABASE_JWT_SECRET, DATABASE_URL doldur
make run               # :8080'de başlar
```
Sağlık kontrolü: `curl localhost:8080/api/v1/health`

### Frontend
```bash
cd web
cp .env.example .env   # VITE_SUPABASE_URL, VITE_SUPABASE_ANON_KEY
npm install
npm run dev            # :5173, /api proxy'si backend'e gider
```
Local modda test: tarayıcıda `http://localhost:5173` → bir konuda "Çalışmaya Başla" → çöz → sonuç/net.

## Kurallar
- Üyeliksiz test çözülebilir, DB'ye kaydedilmez.
- AI yalnızca `cikmis/`'ten benzer soru üretir → `generated/`.
- Quiz/deneme sadece `generated/`'den beslenir; her soru bir kez kullanılır.
- Üye istatistikleri `attempts` tablosunda; net = doğru − yanlış/4.
