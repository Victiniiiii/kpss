import { createClient, type SupabaseClient, type User } from '@supabase/supabase-js';
import { config } from './config';

let client: SupabaseClient | null | undefined;

// Supabase yapılandırılmadıysa null döner; uygulama anonim modda çalışır.
export function getSupabase(): SupabaseClient | null {
  if (client === undefined) {
    client =
      config.supabaseUrl && config.supabaseAnonKey
        ? createClient(config.supabaseUrl, config.supabaseAnonKey)
        : null;
  }
  return client;
}

export function authEnabled(): boolean {
  return getSupabase() !== null;
}

export async function getSessionUser(): Promise<User | null> {
  const sb = getSupabase();
  if (!sb) return null;
  const { data } = await sb.auth.getSession();
  return data.session?.user ?? null;
}

export async function signUp(email: string, password: string) {
  const sb = getSupabase();
  if (!sb) return { user: null, error: new Error('Supabase yapılandırılmadı') };
  const { data, error } = await sb.auth.signUp({ email, password });
  return { user: data.user, error };
}

export async function signIn(email: string, password: string) {
  const sb = getSupabase();
  if (!sb) return { user: null, error: new Error('Supabase yapılandırılmadı') };
  const { data, error } = await sb.auth.signInWithPassword({ email, password });
  return { user: data.user, error };
}

export async function signOut() {
  const sb = getSupabase();
  if (!sb) return;
  await sb.auth.signOut();
}
