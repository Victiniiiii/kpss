// index.json, build-data.mjs tarafından üretilir.
import indexRaw from '../data/index.json';
import type { Topic } from './types';

const topics = indexRaw as Topic[];

export function getTopics(): Topic[] {
  return topics;
}

export function getTopic(ders: string, konu: string): Topic | undefined {
  return topics.find((t) => t.ders === ders && t.konu === konu);
}

export function getDersList(): string[] {
  return [...new Set(topics.map((t) => t.ders))];
}