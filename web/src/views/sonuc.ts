import { registerRoute } from '../router';
import { getSession, getResult, formatDuration } from '../lib/session';
import { api } from '../api';
import { authEnabled, getSessionUser } from '../auth';
import { escapeHtml } from './auth';

registerRoute('/sonuc', {
  title: 'Sonuç',
  render: (container) => {
    const result = getResult();
    if (!result) {
      container.innerHTML = `
        <div class="container">
          <p>Henüz çözülmüş bir test yok.</p>
<a href="/" data-link class="btn-link">← Ana sayfa</a>
        </div>`;
      return;
    }

    const pct = result.correct + result.wrong + result.blank > 0
      ? Math.round((result.correct / (result.correct + result.wrong + result.blank)) * 100)
      : 0;

    const items = result.detail.map((d, i) => {
      const given = d.given;
      const correctOpt = d.question.dogrucevap.toLowerCase();
      const state = !given ? 'blank' : d.correct ? 'ok' : 'bad';
      const icons = { ok: '✓', bad: '✗', blank: '—' }[state];
      const givenLabel = given ? given.toUpperCase() : 'Boş';
      const answerLine = d.correct
        ? `Doğru cevap: <strong>${correctOpt.toUpperCase()}</strong>`
        : `Senin cevabın: ${givenLabel} · Doğru cevap: <strong>${correctOpt.toUpperCase()}</strong>`;
      return `
        <li class="sonuc-item ${state}">
          <span class="sonuc-icon">${icons}</span>
          <div>
            <div class="sonuc-q">${i + 1}. ${escapeHtml(d.question.soru).replace(/\n/g, '<br>')}</div>
            <div class="sonuc-a">${answerLine}</div>
          </div>
        </li>`;
    }).join('');

    container.innerHTML = `
      <div class="container">
        <header class="topbar"><h1>Sonuç</h1><a href="/" data-link class="btn-link">← Ana sayfa</a></header>
        <div class="sonuc-ozet">
          <div><span class="big">${result.correct}</span> Doğru</div>
          <div><span class="big bad">${result.wrong}</span> Yanlış</div>
          <div><span class="big blank">${result.blank}</span> Boş</div>
          <div><span class="big net">${result.net}</span> Net</div>
          <div class="muted">Başarı: %${pct} · Süre: ${formatDuration(result.durationSec)}</div>
        </div>
        <div id="kayit-alani"></div>
        <ul class="sonuc-list">${items}</ul>
      </div>`;

    // Auth aktif ve admin testinden çözüldüyse sonucu kaydetmeyi öner.
    const session = getSession();
    const kayit = container.querySelector<HTMLElement>('#kayit-alani')!;
    if (authEnabled() && session?.testId) {
      kayit.innerHTML = `<button id="kaydet" class="btn">💾 Analiz için kaydet</button>`;
      container.querySelector('#kaydet')!.addEventListener('click', async (e) => {
        const btn = e.currentTarget as HTMLButtonElement;
        btn.disabled = true;
        const user = await getSessionUser();
        if (!user) {
          kayit.innerHTML = `<p class="muted">Önce giriş yapmalısın.</p>`;
          return;
        }
        const answers = result.detail.map((d) => (d.correct ? 'd' : d.given ? 'y' : 'b')).join('');
        try {
          await api.attempts({
            test_id: session.testId!,
            answers,
            correct: result.correct,
            wrong: result.wrong,
            blank: result.blank,
            net: result.net,
            duration_sec: result.durationSec,
          });
          kayit.innerHTML = `<p class="muted ok">Sonuç kaydedildi.</p>`;
        } catch (err) {
          kayit.innerHTML = `<p class="error">Kaydedilemedi: ${escapeHtml((err as Error).message)}</p>`;
        }
      });
    }
  },
});