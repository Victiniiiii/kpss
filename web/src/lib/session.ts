import type { Question } from './types';

export interface SolveSession {
  questions: Question[];
  answers: (string | null)[]; // 'a'..'e' veya null
  title: string;
  startedAt: number;
  testId?: string; // admin testi ise (dev-tests veya Supabase) id'si
}

export interface QuestionDetail {
  question: Question;
  given: string | null;
  correct: boolean;
}

export interface SolveResult {
  correct: number;
  wrong: number;
  blank: number;
  net: number;
  durationSec: number;
  detail: QuestionDetail[];
}

// ÖSYM kuralı: net = doğru − yanlış / 4
export function computeNet(correct: number, wrong: number): number {
  const net = correct - wrong / 4;
  return Math.round(net * 100) / 100;
}

export function buildResult(s: SolveSession): SolveResult {
  let correct = 0;
  let wrong = 0;
  let blank = 0;

  const detail = s.questions.map((q, i) => {
    const given = s.answers[i];
    const isCorrect = given !== null && given.toLowerCase() === q.dogrucevap.toLowerCase();
    if (given === null) blank++;
    else if (isCorrect) correct++;
    else wrong++;
    return { question: q, given, correct: isCorrect };
  });

  return {
    correct,
    wrong,
    blank,
    net: computeNet(correct, wrong),
    durationSec: Math.round((Date.now() - s.startedAt) / 1000),
    detail,
  };
}

let lastSession: SolveSession | null = null;
let lastResult: SolveResult | null = null;

export function setSession(s: SolveSession) {
  lastSession = s;
  lastResult = null;
}

export function getSession(): SolveSession | null {
  return lastSession;
}

export function setResult(r: SolveResult) {
  lastResult = r;
}

export function getResult(): SolveResult | null {
  return lastResult;
}

export function shuffle<T>(arr: T[]): T[] {
  const a = arr.slice();
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

export function formatDuration(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export const OPTION_LABELS = ['a', 'b', 'c', 'd', 'e'] as const;
