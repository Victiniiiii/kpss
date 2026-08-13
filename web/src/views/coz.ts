import { registerRoute, navigate, type ViewParams } from '../router';
import { loadKonu } from '../lib/questions';
import { loadTest, resolveTestQuestions } from '../lib/tests';
import { api } from '../api';
import type { Question } from '../lib/types';
import {
  setSession,
  setResult,
  buildResult,
  shuffle,
  formatDuration,
  OPTION_LABELS,
} from '../lib/session';
import { escapeHtml } from './auth';

const QUIZ_SIZE = 15;

// Backend Slugify ile aynı mantık: Türkçe adlar -> dosya slug'ı
function slugify(s: string): string {
  const map: Record<string, string> = {
    ç: 'c', Ç: 'c', ğ: 'g', Ğ: 'g', ı: 'i', İ: 'i', I: 'i',
    ö: 'o', Ö: 'o', ş: 's', Ş: 's', ü: 'u', Ü: 'u',
  };
  let out = '';
  for (const ch of s) {
    if (map[ch]) out += map[ch];
    else if (/[a-zA-Z0-9]/.test(ch)) out += ch.toLowerCase();
    else if (ch === ' ' || ch === '-') out += '_';
  }
  return out;
}

// Konu çalışması: seçilen konudan, generated varsa ondan; yoksa cikmis'ten 15 soru.
async function buildQuiz(ders: string, konu: string): Promise<Question[]> {
  const generated = await loadKonu(ders, konu, 'generated');
  if (generated.length > 0) {
    return shuffle(generated).slice(0, QUIZ_SIZE);
  }
  const cikmis = await loadKonu(ders, konu, 'cikmis');
  return shuffle(cikmis).slice(0, QUIZ_SIZE);
}

// Deneme: sorudagilimi.csv dağılımına göre her konudan, önce generated'dan.
async function buildDeneme(): Promise<{ title: string; questions: Question[] }> {
  const dist = await api.denemeDagilimi();
  const all: Question[] = [];

  for (const d of dist) {
    const ders = slugify(d.ders);
    const konu = slugify(d.konu);
    const generated = await loadKonu(ders, konu, 'generated');
    const picked = shuffle(generated).slice(0, d.adet);
    all.push(...picked);
  }

  if (all.length === 0) {
    throw new Error('Deneme için yeterli generated soru yok.');
  }
  return { title: 'Deneme', questions: all };
}

registerRoute('/coz', {
  title: 'Çöz',
  render: async (container, params: ViewParams) => {
    const tip = params.tip ?? 'quiz';
    let title = 'Konu Çalışması';
    let questions: Question[] = [];
    let testId: string | undefined;

    container.innerHTML = `<div class="container"><p id="msg">Hazırlanıyor…</p></div>`;

    try {
      if (params.test) {
        const test = await loadTest(params.test);
        if (!test) throw new Error('Test bulunamadı.');
        title = test.isim || 'Test';
        testId = test.id;
        questions = await resolveTestQuestions(test);
      } else if (tip === 'deneme') {
        const d = await buildDeneme();
        title = d.title;
        questions = d.questions;
      } else {
        const ders = params.ders ?? '';
        const konu = params.konu ?? '';
        if (!ders || !konu) {
          throw new Error('ders ve konu parametreleri gerekli');
        }
        title = `${konu.replace(/_/g, ' ')} Çalışması`;
        questions = await buildQuiz(ders, konu);
      }
    } catch (e) {
      container.innerHTML = `<div class="container"><p class="error">${escapeHtml((e as Error).message)}</p><a href="/" data-link class="btn-link">← Geri</a></div>`;
      return;
    }

    if (questions.length === 0) {
      container.innerHTML = `<div class="container"><p>Bu konuda çözülecek soru yok.</p><a href="/" data-link class="btn-link">← Geri</a></div>`;
      return;
    }

    const answers: (string | null)[] = Array(questions.length).fill(null);
    let index = 0;
    let startTime = Date.now();

    const timerEl = document.createElement('span');
    const timerInt = setInterval(() => {
      timerEl.textContent = formatDuration(Math.floor((Date.now() - startTime) / 1000));
    }, 1000);

    const finish = () => {
      clearInterval(timerInt);
      const session = {
        questions,
        answers: answers.slice(),
        title,
        startedAt: startTime,
        testId,
      };
      setSession(session);
      setResult(buildResult(session));
      navigate('/sonuc');
    };

    container.innerHTML = `
      <div class="container">
        <div class="coz-header">
          <div><strong>${escapeHtml(title)}</strong></div>
          <div class="timer">⏱ <span id="timer-el">00:00</span></div>
          <button id="bitir" class="btn btn-danger">Bitir</button>
        </div>
        <div class="progress"><span id="pbar"></span></div>
        <div id="qarea"></div>
      </div>`;

    container.querySelector('#timer-el')!.appendChild(timerEl);
    container.querySelector('#bitir')!.addEventListener('click', finish);

    const qarea = container.querySelector<HTMLElement>('#qarea')!;
    const pbar = container.querySelector<HTMLElement>('#pbar')!;

    function render() {
      const q = questions[index];
      const opts = OPTION_LABELS.map((l) => {
        const val = q[l as keyof Question] as string;
        const sel = answers[index] === l ? ' selected' : '';
        return `<button class="opt${sel}" data-l="${l}">${l.toUpperCase()}) ${escapeHtml(val)}</button>`;
      }).join('');

      qarea.innerHTML = `
        <div class="q-meta">Soru ${index + 1}/${questions.length}</div>
        <div class="q-text">${escapeHtml(q.soru).replace(/\n/g, '<br>')}</div>
        <div class="opts">${opts}</div>
        <div class="q-nav">
          ${index > 0 ? '<button id="prev" class="btn">‹ Önceki</button>' : '<span></span>'}
          <span class="q-count">${questions.filter((_, i) => answers[i] !== null).length}/${questions.length} işaretlendi</span>
          <button id="next" class="btn">Sonraki ›</button>
        </div>`;

      qarea.querySelectorAll<HTMLButtonElement>('.opt').forEach((btn) => {
        btn.addEventListener('click', () => {
          answers[index] = btn.dataset.l!;
          render();
        });
      });
      qarea.querySelector('#prev')?.addEventListener('click', () => { index--; render(); });
      qarea.querySelector('#next')?.addEventListener('click', () => { index++; render(); });

      pbar.style.width = `${((index + 1) / questions.length) * 100}%`;
    }

    render();
  },
});