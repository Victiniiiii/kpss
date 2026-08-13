import { registerRoute } from '../router';
import { api, type AnalizSatir } from '../api';
import { authEnabled } from '../auth';
import { escapeHtml } from './auth';

interface DersBlok {
  ders: string;
  satirlar: AnalizSatir[];
  dogru: number;
  yanlis: number;
  bos: number;
  toplam: number;
  net: number;
}

function grupDers(satirlar: AnalizSatir[]): DersBlok[] {
  const map = new Map<string, DersBlok>();
  for (const s of satirlar) {
    let blok = map.get(s.ders);
    if (!blok) {
      blok = { ders: s.ders, satirlar: [], dogru: 0, yanlis: 0, bos: 0, toplam: 0, net: 0 };
      map.set(s.ders, blok);
    }
    blok.satirlar.push(s);
    blok.dogru += s.dogru;
    blok.yanlis += s.yanlis;
    blok.bos += s.bos;
  }
  for (const b of map.values()) {
    b.toplam = b.dogru + b.yanlis + b.bos;
    b.net = Math.round((b.dogru - b.yanlis / 4) * 100) / 100;
  }
  return [...map.values()];
}

registerRoute('/analiz', {
  title: 'Analiz',
  render: async (container) => {
    container.innerHTML = `<div class="container"><p id="analiz-msg">Yükleniyor…</p></div>`;
    const msg = container.querySelector<HTMLElement>('#analiz-msg')!;

    if (!authEnabled()) {
      msg.outerHTML = `
        <p class="muted">Analiz için üyelik gerekli — Supabase yapılandırılmadı.</p>
        <a href="/" data-link class="btn-link">← Ana sayfa</a>`;
      return;
    }

    let satirlar: AnalizSatir[];
    try {
      satirlar = await api.analiz();
    } catch (e) {
      container.innerHTML = `<div class="container"><p class="error">${escapeHtml((e as Error).message)}</p><a href="/" data-link class="btn-link">← Geri</a></div>`;
      return;
    }

    if (!satirlar.length) {
      container.innerHTML = `
        <div class="container">
<header class="topbar"><h1>Analiz</h1><a href="/" data-link class="btn-link">← Ana sayfa</a></header>
          <p class="muted">Henüz analiz verisi yok — önce bir test çözüp sonucu kaydedin.</p>
        </div>`;
      return;
    }

    const bloklar = grupDers(satirlar);
    let toplamD = 0, toplamY = 0, toplamB = 0;
    for (const b of bloklar) { toplamD += b.dogru; toplamY += b.yanlis; toplamB += b.bos; }
    const toplamNet = Math.round((toplamD - toplamY / 4) * 100) / 100;

    const html = bloklar.map((b) => `
      <section class="ders-section">
        <h2>${escapeHtml(b.ders)} <span class="muted">· ${b.toplam} soru · net ${b.net}</span></h2>
        <table class="konu-tablo">
          <thead><tr><th>Konu</th><th>Doğru</th><th>Yanlış</th><th>Boş</th><th>Net</th><th>Başarı</th></tr></thead>
          <tbody>
            ${b.satirlar.map((s) => {
              const c = s.dogru + s.yanlis + s.bos;
              const yuzde = c > 0 ? Math.round((s.dogru / c) * 100) : 0;
              return `<tr>
                <td>${escapeHtml(s.konu)}</td>
                <td>${s.dogru}</td>
                <td>${s.yanlis}</td>
                <td>${s.bos}</td>
                <td>${s.net}</td>
                <td>%${yuzde}</td>
              </tr>`;
            }).join('')}
          </tbody>
        </table>
      </section>`).join('');

    container.innerHTML = `
      <div class="container">
        <header class="topbar"><h1>Analiz</h1><a href="/" data-link class="btn-link">← Ana sayfa</a></header>
        <div class="sonuc-ozet">
          <div><span class="big">${toplamD}</span> Doğru</div>
          <div><span class="big bad">${toplamY}</span> Yanlış</div>
          <div><span class="big blank">${toplamB}</span> Boş</div>
          <div><span class="big net">${toplamNet}</span> Toplam Net</div>
        </div>
        ${html}
      </div>`;
  },
});