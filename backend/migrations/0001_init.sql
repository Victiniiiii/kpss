-- 0001_init.sql
-- M1: profiles (admin bayrağı), tests, attempts tabloları + RLS

-- Profiller: auth.users ile 1-1
create table if not exists public.profiles (
  id uuid primary key references auth.users (id) on delete cascade,
  email text not null,
  is_admin boolean not null default false,
  created_at timestamptz not null default now()
);

-- Test tanımları (quiz / deneme)
create table if not exists public.tests (
  id uuid primary key default gen_random_uuid(),
  isim text not null,                     -- test/quiz/deneme adı (örn. "Tarih Deneme 1")
  type text not null check (type in ('quiz', 'deneme')),
  ders text not null,                     -- ders adı (örn. "turkce", "tarih")
  konu text,                              -- quiz için konu slug'ı, deneme için null
  question_ids jsonb not null default '[]',  -- sıralı soru id'leri
  duration_min int not null default 0,       -- 0 = süresiz
  created_by uuid references public.profiles (id),
  created_at timestamptz not null default now(),
  published boolean not null default false
);

-- Çözüm denemeleri (sadece üyeler)
create table if not exists public.attempts (
  id uuid primary key default gen_random_uuid(),
  user_id uuid not null references public.profiles (id) on delete cascade,
  test_id uuid not null references public.tests (id) on delete cascade,
  answers text not null,                     -- ör. "ddyyddb" (doğru/doğru/yanlış...)
  correct int not null default 0,
  wrong int not null default 0,
  blank int not null default 0,
  net numeric(6,2) not null default 0,
  duration_sec int not null default 0,
  created_at timestamptz not null default now()
);

create index if not exists idx_attempts_user on public.attempts (user_id, created_at desc);
create index if not exists idx_tests_published on public.tests (published);

-- Yeni kayıt olan kullanıcı için otomatik profil satırı
create or replace function public.handle_new_user()
returns trigger
language plpgsql
security definer set search_path = public
as $$
begin
  insert into public.profiles (id, email, is_admin)
  values (new.id, new.email, false)
  on conflict (id) do nothing;
  return new;
end;
$$;

create trigger on_auth_user_created
  after insert on auth.users
  for each row execute procedure public.handle_new_user();

-- Admin bayrağını elle açmak için (tek seferlik):
-- update public.profiles set is_admin = true where email = 'sizin@eposta.com';

-- RLS
alter table public.profiles enable row level security;
alter table public.tests enable row level security;
alter table public.attempts enable row level security;

-- Profil: kullanıcı kendi profilini görebilir/güncelleyebilir
create policy "kendi profili" on public.profiles
  for select using (auth.uid() = id);
create policy "kendi profili guncelle" on public.profiles
  for update using (auth.uid() = id);

-- Testler: yayınlananlar herkese açık; admin hepsini yönetir
create policy "yayinlanan testler herkese" on public.tests
  for select using (published = true);
create policy "admin test yonetir" on public.tests
  for all using (exists (select 1 from public.profiles where id = auth.uid() and is_admin = true))
  with check (exists (select 1 from public.profiles where id = auth.uid() and is_admin = true));

-- Attempts: kullanıcı kendi kayıtlarını görür/yazar; admin hepsini görür
create policy "kendi attemptlari" on public.attempts
  for all using (auth.uid() = user_id)
  with check (auth.uid() = user_id);
