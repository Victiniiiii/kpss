#!/usr/bin/env node
// build-data.mjs
// questions/ klasörünü okuyup web/src/data/ altında kullanılabilir veri modülleri üretir.
// Çalıştırma: node scripts/build-data.mjs   (web/ içinden)
// Üretir:
//   src/data/index.json          -> ders/konu listesi + sayılar
//   src/data/<ders>/cikmis.json  -> her ders için çıkmış sorular
//   src/data/<ders>/generated.json

import { readdirSync, readFileSync, writeFileSync, mkdirSync, existsSync, statSync } from 'node:fs';
import { join, dirname, basename } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const QUESTIONS_ROOT = join(__dirname, '..', '..', 'questions');
const OUT_ROOT = join(__dirname, '..', 'src', 'data');

const VALID = new Set(['A', 'B', 'C', 'D', 'E']);
const errors = [];

function fail(msg) {
  errors.push(msg);
  console.error(`HATA: ${msg}`);
}

function validate(q, file) {
  if (!q || typeof q !== 'object') return fail(`${file}: soru nesnesi değil`);
  for (const k of ['id', 'soru', 'a', 'b', 'c', 'd', 'e', 'dogrucevap']) {
    if (typeof q[k] !== 'string' || q[k].trim() === '') return fail(`${file} (${q.id ?? '?'}): eksik alan "${k}"`);
  }
  const dc = q.dogrucevap.toUpperCase();
  if (!VALID.has(dc)) return fail(`${file} (${q.id}): dogrucevap "${q.dogrucevap}" geçersiz`);
  q.dogrucevap = dc;
  return true;
}

function walkSource(kaynak) {
  const base = join(QUESTIONS_ROOT, kaynak);
  const out = {};
  if (!existsSync(base)) return out;
  for (const ders of readdirSync(base)) {
    const dersPath = join(base, ders);
    if (!statSync(dersPath).isDirectory()) continue;
    const konular = {};
    for (const file of readdirSync(dersPath)) {
      if (!file.endsWith('.json')) continue;
      const konu = basename(file, '.json');
      const fullPath = join(dersPath, file);
      const raw = JSON.parse(readFileSync(fullPath, 'utf8'));
      if (!Array.isArray(raw)) return fail(`${fullPath}: JSON dizi olmalı`);
      const sorular = [];
      for (const q of raw) {
        if (validate({ ...q }, fullPath)) sorular.push({ ...q, ders, konu, kaynak });
      }
      konular[konu] = sorular;
    }
    if (Object.keys(konular).length) out[ders] = konular;
  }
  return out;
}

const cikmis = walkSource('cikmis');
const generated = walkSource('generated');

// id çakışmalarını ve kaynak dosyalardaki id dışındaki alanlara dokunmadığımızı doğrula
const seen = new Map();
for (const [kaynak, data] of [['cikmis', cikmis], ['generated', generated]]) {
  for (const [ders, konular] of Object.entries(data)) {
    for (const [konu, sorular] of Object.entries(konular)) {
      for (const q of sorular) {
        if (seen.has(q.id)) {
          fail(`çift ID ${q.id} (${seen.get(q.id)} ve ${kaynak}/${ders}/${konu})`);
        } else {
          seen.set(q.id, `${kaynak}/${ders}/${konu}`);
        }
      }
    }
  }
}

// index.json: ders+konu + sayılar
const index = [];
for (const ders of new Set([...Object.keys(cikmis), ...Object.keys(generated)]).keys()) {
  for (const konu of new Set([...(cikmis[ders] ? Object.keys(cikmis[ders]) : []), ...(generated[ders] ? Object.keys(generated[ders]) : [])])) {
    index.push({
      ders,
      konu,
      cikmis: cikmis[ders]?.[konu]?.length ?? 0,
      generated: generated[ders]?.[konu]?.length ?? 0,
    });
  }
}
index.sort((a, b) => a.ders.localeCompare(b.ders) || a.konu.localeCompare(b.konu));

if (errors.length) {
  console.error(`${errors.length} hata bulundu, çıktı üretilmedi.`);
  process.exit(1);
}

// Yaz
for (const [kaynak, data] of [['cikmis', cikmis], ['generated', generated]]) {
  for (const [ders, konular] of Object.entries(data)) {
    const dir = join(OUT_ROOT, ders);
    mkdirSync(dir, { recursive: true });
    writeFileSync(join(dir, `${kaynak}.json`), JSON.stringify(konular));
  }
}
mkdirSync(OUT_ROOT, { recursive: true });
writeFileSync(join(OUT_ROOT, 'index.json'), JSON.stringify(index));

const total = [...seen.values()].length; // her id bir
let count = 0;
for (const data of [cikmis, generated]) for (const konular of Object.values(data)) for (const sorular of Object.values(konular)) count += sorular.length;
console.log(`OK: ${count} soru, ${seen.size} unique id, ${index.length} konu, ${new Set(index.map((x) => x.ders)).size} ders -> web/src/data/`);