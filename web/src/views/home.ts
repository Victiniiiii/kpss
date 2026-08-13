import { registerRoute, navigate } from '../router';
import { getTopics } from '../lib/topics';
import { loadTests } from '../lib/tests';
import { authEnabled } from '../auth';
import { renderUserBar, escapeHtml } from './auth';

interface DersGroup {
  ders: string;
  display: string;
  topics: { konu: string; cikmis: number; generated: number }[];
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
        <div class="home-actions">
          <button id="deneme-btn" class="btn">📝 Deneme Başlat</button>
          ${authEnabled() ? '<button id="analiz-btn" class="btn btn-link">📊 Analiz</button>' : ''}
        </div>
        <div id="test-list"></div>
        <div id="ders-list"></div>
      </div>`;

    await renderUserBar(container.querySelector<HTMLElement>('#userbar')!);

    container.querySelector('#deneme-btn')!.addEventListener('click', () => {
      navigate('/coz?tip=deneme');
    });
    container.querySelector('#analiz-btn')?.addEventListener('click', () => {
      navigate('/analiz');
    });

    await renderTests(container.querySelector<HTMLElement>('#test-list')!);

    const topics = getTopics();
    const groups = new Map<string, DersGroup>();

    for (const t of topics) {
      if (!groups.has(t.ders)) {
        groups.set(t.ders, { ders: t.ders, display: t.ders, topics: [] });
      }
      groups.get(t.ders)!.topics.push({ konu: t.konu, cikmis: t.cikmis, generated: t.generated });
    }

    const list = container.querySelector<HTMLElement>('#ders-list')!;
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
        <thead><tr><th>Konu</th><th>Çıkmış</th><th>Üretilen</th><th></th></tr></thead>
        <tbody></tbody>`;
      const tbody = table.querySelector('tbody')!;

      for (const t of group.topics) {
        const available = t.cikmis + t.generated;
        const tr = document.createElement('tr');
        const btn = document.createElement('button');
        btn.className = 'btn';
        if (available > 0) {
          btn.textContent = 'Çalışmaya Başla';
          btn.addEventListener('click', () => navigate(`/coz?ders=${encodeURIComponent(group.ders)}&konu=${encodeURIComponent(t.konu)}`));
        } else {
          btn.textContent = 'Soru yok';
          btn.disabled = true;
        }
        tr.innerHTML = `
          <td>${escapeHtml(t.konu)}</td>
          <td>${t.cikmis}</td>
          <td>${t.generated}</td>
          <td></td>`;
        tr.querySelector('td:last-child')!.appendChild(btn);
        tbody.appendChild(tr);
      }

      section.appendChild(table);
      list.appendChild(section);
    }

    if (!authEnabled()) {
      const note = document.createElement('p');
      note.className = 'muted';
      note.textContent = 'Şu an local mod: üyelik ve istatistik kapalı (Supabase yok).';
      list.appendChild(note);
    }
  },
});

async function renderTests(container: HTMLElement) {
  const tests = await loadTests();
  if (!tests.length) {
    container.innerHTML = `<section class="muted">Hazır test yok — admin panelinden oluşturmazsanız burada görünmez.</section>`;
    return;
  }

  const block = document.createElement('section');
  block.className = 'ders-section';
  block.innerHTML = `<h2>Hazır Testler</h2>`;

  const itemList = document.createElement('div');
  itemList.className = 'test-list';
  for (const t of tests) {
    if (!t.published) continue;
    const item = document.createElement('div');
    item.className = 'test-item';
    const badge = t.type === 'deneme' ? 'Deneme' : 'Quiz';
    const span = document.createElement('span');
    span.className = 'test-badge';
    span.textContent = badge;
    const name = document.createElement('strong');
    name.textContent = t.isim;
    const count = document.createElement('span');
    count.className = 'muted';
    count.textContent = `${t.question_ids.length} soru`;
    const btn = document.createElement('button');
    btn.className = 'btn';
    btn.textContent = 'Çöz';
    btn.addEventListener('click', () => navigate(`/coz?test=${encodeURIComponent(t.id)}`));

    item.append(span, name, count, btn);
    itemList.appendChild(item);
  }
  block.appendChild(itemList);
  container.replaceChildren(block);
}