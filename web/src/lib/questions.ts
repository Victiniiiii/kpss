// Soru veri katmanı: build-data.mjs'in ürettiği src/data/*.json modüllerini okur.
import type { Question } from './types';

export interface DersData {
  [konu: string]: Question[];
}

// Vite import.meta.glob: src/data/*/cikmis.json ve generated.json'ı modül olarak al.
// Anahtar biçimi: /src/data/<ders>/cikmis.json
const cikmisModules = import.meta.glob<{ default: DersData }>('/src/data/*/cikmis.json');
const generatedModules = import.meta.glob<{ default: DersData }>('/src/data/*/generated.json');

function keyFor(ders: string, kaynak: 'cikmis' | 'generated'): string {
  return `/src/data/${ders}/${kaynak}.json`;
}

export async function loadKonu(ders: string, konu: string, kaynak: 'cikmis' | 'generated'): Promise<Question[]> {
  const mods = kaynak === 'cikmis' ? cikmisModules : generatedModules;
  const mod = mods[keyFor(ders, kaynak)];
  if (!mod) return [];
  const data = await mod();
  return (data.default[konu] ?? []) as Question[];
}

export async function loadAllDersten(ders: string, kaynak: 'cikmis' | 'generated'): Promise<Question[]> {
  const mods = kaynak === 'cikmis' ? cikmisModules : generatedModules;
  const mod = mods[keyFor(ders, kaynak)];
  if (!mod) return [];
  const data = await mod();
  const out: Question[] = [];
  for (const konu of Object.keys(data.default)) {
    out.push(...(data.default[konu] as Question[]));
  }
  return out;
}