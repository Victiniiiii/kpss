import { getSupabase } from './auth';
import type { Distribution } from './lib/types';

// Statik site: sorular artık bundle'dan gelir. API yalnızca opsiyonel
// sağlık kontrolü için kullanılır (local modda anlamsız → devre dışı).

async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(init.headers as Record<string, string>),
  };
  const sb = getSupabase();
  if (sb) {
    const { data } = await sb.auth.getSession();
    if (data.session) {
      headers.Authorization = `Bearer ${data.session.access_token}`;
    }
  }

  const res = await fetch(path, { ...init, headers });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error ?? `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export const api = {
  health: () => apiRequest<{ status: string; db: string }>('/api/v1/health'),
  denemeDagilimi: () => apiRequest<Distribution[]>('/api/v1/deneme-dagilimi'),
  analiz: () => apiRequest<AnalizSatir[]>('/api/v1/analiz'),
  attemptsList: () => apiRequest<Attempt[]>('/api/v1/attempts'),
  attempts: (p: AttemptPayload) =>
    apiRequest<{ status: string }>('/api/v1/attempts', {
      method: 'POST',
      body: JSON.stringify(p),
    }),
};

export interface Attempt {
  test_id: string;
  correct: number;
  wrong: number;
  blank: number;
  net: number;
  duration_sec?: number;
  test_isim?: string;
  created_at?: string;
}

export interface AnalizSatir {
  ders: string;
  konu: string;
  dogru: number;
  yanlis: number;
  bos: number;
  net: number;
}

export interface AttemptPayload {
  test_id: string;
  answers: string;
  correct: number;
  wrong: number;
  blank: number;
  net: number;
  duration_sec: number;
}