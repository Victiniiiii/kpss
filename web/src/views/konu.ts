import { registerRoute, navigate, type ViewParams } from '../router';
import { loadKonuTests } from '../lib/tests';
import { api, type Attempt } from '../api';
import { getSessionUser } from '../auth';
import { getSession, getResult, formatDuration } from '../lib/session';
import { escapeHtml } from './auth';

// Test bazlı en son deneme sonucu: önce mevcut oturum (az önce çözülen),
// sonra Supabase attempts (üyelik gerekir).
function fmtStats(a: Attempt): string {
  const parts = [
    `<span class="ok">✓${a.correct}</span>`,
    `<span class="bad">✗${a.wrong}</span>`,
    `<span class="muted">–${a.blank}</span>`,
  ];
  if (a.duration_sec != null) {
    parts.push(`<span class="muted">⏱${formatDuration(a.duration_sec)}</span>`);
  }
  return parts.join(' ');
}

async function loadAttemptMap(): Promise<Map<string, Attempt>> {
  const map = new Map<string, Attempt>();

  // Az önce çözülmüş testin sonucu (oturum belleği) önceliklidir.
  const session = getSession();
  const result = getResult();
  if (session?.testId && result) {
    map.set(session.testId, {
      test_id: session.testId,
      correct: result.correct,
      wrong: result.wrong,
      blank: result.blank,
      net: result.net,
      duration_sec: result.durationSec,
    });
  }

  const user = await getSessionUser();
  if (!user) return map;
  try {
    const list = await api.attemptsList();
    for (const a of list) {
      // En son kaydı tut (backend created_at desc döner).
      if (!map.has(a.test_id)) map.set(a.test_id, a);
    }
  } catch {
    // Üyeliğe bağlı bilgi; hata olursa sessiz geç (401 gibi).
  }
  return map;
}

registerRoute('/testler', {
  title: 'Konu Testleri',
  render: async (container, params: ViewParams) => {
    const ders = params.ders ?? '';
    const konu = params.konu ?? '';
    const ad = konu.replace(/_/g, ' ');

    container.innerHTML = `
      <div class="container">
        <header class="topbar">
          <h1>${escapeHtml(ad)}</h1>
          <a href="/" data-link class="btn-link">← Ana sayfa</a>
        </header>
        <p id="msg">Yükleniyor…</p>
      </div>`;

    const msg = container.querySelector<HTMLElement>('#msg')!;
    const tests = await loadKonuTests(ders, konu);

    if (!tests.length) {
      msg.outerHTML = `<p class="muted">Bu konuda henüz test yok.</p>`;
      return;
    }

    const attemptMap = await loadAttemptMap();

    const list = document.createElement('div');
    list.className = 'test-list';

    for (const t of tests) {
      const item = document.createElement('div');
      item.className = 'test-item';
      const stats = attemptMap.get(t.id);

      const name = document.createElement('strong');
      name.textContent = t.isim || 'Test';

      const count = document.createElement('span');
      count.className = 'muted';
      if (stats) {
        count.innerHTML = `${t.question_ids.length} soru · <span class="test-stats">${fmtStats(stats)}</span>`;
      } else {
        count.textContent = `${t.question_ids.length} soru`;
      }

      const btn = document.createElement('button');
      btn.className = 'btn';
      btn.textContent = 'Çöz';
      btn.addEventListener('click', () => navigate(`/coz?test=${encodeURIComponent(t.id)}`));

      item.append(name, count, btn);
      list.appendChild(item);
    }

    msg.replaceWith(list);
  },
});