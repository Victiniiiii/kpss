import { registerRoute, navigate } from '../router';
import { getTopics } from '../lib/topics';
import { loadTests, loadDenemeler } from '../lib/tests';
import { renderUserBar, escapeHtml } from './auth';

interface DersGroup {
  ders: string;
  display: string;
  topics: { konu: string; testSayisi: number }[];
}

registerRoute('/', {
  title: 'Ana Sayfa',
  render: async (container) => {
    container.innerHTML = `
      <div class="container">
        <header class="topbar">
          <h1>KPSS AI Çalışma</h1>
          <div id="userbar"></div>
        </header>
        <div id="deneme-list">
          <section class="ders-section"><h2>Denemeler</h2><p class="muted">Yükleniyor…</p></section>
        </div>
        <div id="ders-list"></div>
      </div>`;

    await renderUserBar(container.querySelector<HTMLElement>('#userbar')!);
    await renderDenemeler(container.querySelector<HTMLElement>('#deneme-list')!);
    await renderKonular(container.querySelector<HTMLElement>('#ders-list')!);
  },
});

async function renderDenemeler(container: HTMLElement) {
  const denemeler = await loadDenemeler();
  if (!denemeler.length) {
    container.innerHTML = `
      <section class="ders-section">
        <h2>Denemeler</h2>
        <p class="muted">Henüz deneme yok.</p>
      </section>`;
    return;
  }

  const block = document.createElement('section');
  block.className = 'ders-section';
  block.innerHTML = `<h2>Denemeler</h2>`;

  const list = document.createElement('div');
  list.className = 'test-list';
  for (const t of denemeler) {
    const item = document.createElement('div');
    item.className = 'test-item';
    const badge = document.createElement('span');
    badge.className = 'test-badge';
    badge.textContent = 'Deneme';
    const name = document.createElement('strong');
    name.textContent = t.isim || 'Deneme';
    const count = document.createElement('span');
    count.className = 'muted';
    count.textContent = `${t.question_ids.length} soru`;
    const btn = document.createElement('button');
    btn.className = 'btn';
    btn.textContent = 'Çöz';
    btn.addEventListener('click', () => navigate(`/coz?test=${encodeURIComponent(t.id)}`));
    item.append(badge, name, count, btn);
    list.appendChild(item);
  }
  block.appendChild(list);
  container.replaceChildren(block);
}

async function renderKonular(container: HTMLElement) {
  const tests = await loadTests();
  // Konu başına quiz test sayısı
  const sayac = new Map<string, number>();
  for (const t of tests) {
    if (t.type === 'quiz') {
      const k = `${t.ders}\x00${t.konu ?? ''}`;
      sayac.set(k, (sayac.get(k) ?? 0) + 1);
    }
  }

  const topics = getTopics();
  const groups = new Map<string, DersGroup>();
  for (const t of topics) {
    if (!groups.has(t.ders)) groups.set(t.ders, { ders: t.ders, display: t.ders, topics: [] });
  }

  for (const group of groups.values()) {
    for (const t of topics) {
      if (t.ders !== group.ders) continue;
      if (group.topics.some((x) => x.konu === t.konu)) continue;
      group.topics.push({ konu: t.konu, testSayisi: sayac.get(`${t.ders}\x00${t.konu}`) ?? 0 });
    }
  }

  const list = container;
  list.innerHTML = '';

  for (const group of groups.values()) {
    const section = document.createElement('section');
    section.className = 'ders-section';
    const h = document.createElement('h2');
    h.textContent = group.ders;
    section.appendChild(h);

    const table = document.createElement('table');
    table.className = 'konu-tablo';
    table.innerHTML = `
      <thead><tr><th>Konu</th><th>Test</th><th></th></tr></thead>
      <tbody></tbody>`;
    const tbody = table.querySelector('tbody')!;

    for (const t of group.topics) {
      const tr = document.createElement('tr');
      const btn = document.createElement('button');
      btn.className = 'btn';
      if (t.testSayisi > 0) {
        btn.textContent = 'Testler ›';
        btn.addEventListener('click', () => {
          navigate(`/testler?ders=${encodeURIComponent(group.ders)}&konu=${encodeURIComponent(t.konu)}`);
        });
      } else {
        btn.textContent = 'Test yok';
        btn.disabled = true;
      }
      tr.innerHTML = `
        <td>${escapeHtml(t.konu)}</td>
        <td>${t.testSayisi}</td>
        <td></td>`;
      tr.querySelector('td:last-child')!.appendChild(btn);
      tbody.appendChild(tr);
    }

    section.appendChild(table);
    list.appendChild(section);
  }
}