// Test veri katmanı: Supabase'deki yayınlanmış testleri okur (auth varsa);
// Supabase yoksa dev-tests.json (admin panelinin lokal çıktısı) kullanılır.
// Sorular generated havuzundaki Question nesnelerine çözülür.
import { getSupabase } from '../auth';
import type { Question, Test } from './types';
import type { DersData } from './questions';

const testModules = import.meta.glob<{ default: Test[] }>('/src/data/dev-tests.json');
const generatedModules = import.meta.glob<{ default: DersData }>('/src/data/*/generated.json');
const cikmisModules = import.meta.glob<{ default: DersData }>('/src/data/*/cikmis.json');

function mapRow(r: Record<string, unknown>): Test {
  return {
    id: String(r.id ?? ''),
    isim: String(r.isim ?? ''),
    type: r.type === 'deneme' ? 'deneme' : 'quiz',
    ders: String(r.ders ?? ''),
    konu: r.konu ? String(r.konu) : undefined,
    question_ids: (r.question_ids as unknown[])?.map(String) ?? [],
    duration_min: Number(r.duration_min ?? 0),
  };
}

export async function loadTests(): Promise<Test[]> {
  const sb = getSupabase();
  if (sb) {
    const { data, error } = await sb
      .from('tests')
      .select('id,isim,type,ders,konu,question_ids,duration_min')
      .order('created_at', { ascending: false });
    if (!error && data && data.length) {
      return (data as Record<string, unknown>[]).map(mapRow);
    }
  }

  const keys = Object.keys(testModules);
  if (!keys.length) return [];
  const mod = await testModules[keys[0]]();
  return (mod.default ?? []) as Test[];
}

export async function loadTest(id: string): Promise<Test | undefined> {
  const tests = await loadTests();
  return tests.find((t) => t.id === id);
}

// Bir konuya ait quiz testleri (ders+konu eşleşmesi).
export async function loadKonuTests(ders: string, konu: string): Promise<Test[]> {
  const tests = await loadTests();
  return tests.filter((t) => t.type === 'quiz' && t.ders === ders && t.konu === konu);
}

// Deneme testleri.
export async function loadDenemeler(): Promise<Test[]> {
  const tests = await loadTests();
  return tests.filter((t) => t.type === 'deneme');
}

// Sorular generated havuzunda saklı; id'leri Question nesnesine çözer.
// Testteki sırayı korur; eksik/kilitlememiş id'leri atlar.
// Önce generated, bulunamazsa cikmis aranır (testler genelde generated'dan kurulur).
export async function resolveTestQuestions(t: Test): Promise<Question[]> {
  const wanted = new Set(t.question_ids);
  if (wanted.size === 0) return [];

  const byID = new Map<string, Question>();
  for (const [key, loader] of [
    ...Object.entries(generatedModules),
    ...Object.entries(cikmisModules),
  ]) {
    const data = await loader();
    for (const konu of Object.keys(data.default)) {
      for (const q of data.default[konu]) {
        if (wanted.has(q.id) && !byID.has(q.id)) {
          byID.set(q.id, q);
        }
      }
    }
  }

  return t.question_ids.map((id) => byID.get(id)).filter((q): q is Question => !!q);
}