import { registerRoute, navigate } from '../router';
import { getSessionUser, signIn, signUp, signOut } from '../auth';

export function registerAuthViews() {
  registerRoute('/giris', {
    title: 'Giriş',
    render: (container) => {
      container.innerHTML = `
        <div class="auth">
          <h1>Giriş Yap</h1>
          <form id="login-form" novalidate>
            <label>E-posta <input type="email" id="email" required /></label>
            <label>Şifre <input type="password" id="password" required /></label>
            <button type="submit">Giriş</button>
            <p id="error" class="error"></p>
          </form>
          <p style="margin-top:1rem"><a href="#/kayit" data-link>Henüz üye değil misin? Kayıt ol</a></p>
        </div>`;

      const form = container.querySelector<HTMLFormElement>('#login-form')!;
      form.addEventListener('submit', async (e) => {
        e.preventDefault();
        const email = form.querySelector<HTMLInputElement>('#email')!.value;
        const password = form.querySelector<HTMLInputElement>('#password')!.value;
        const { error } = await signIn(email, password);
        if (error) {
          form.querySelector<HTMLElement>('#error')!.textContent = error.message;
          return;
        }
        navigate('/');
      });
    },
  });

  registerRoute('/kayit', {
    title: 'Kayıt',
    render: (container) => {
      container.innerHTML = `
        <div class="auth">
          <h1>Kayıt Ol</h1>
          <form id="signup-form" novalidate>
            <label>E-posta <input type="email" id="email" required /></label>
            <label>Şifre (en az 6 karakter) <input type="password" id="password" minlength="6" required /></label>
            <button type="submit">Kayıt</button>
            <p id="error" class="error"></p>
          </form>
          <p style="margin-top:1rem"><a href="#/giris" data-link>Zaten üye misin? Giriş yap</a></p>
        </div>`;

      const form = container.querySelector<HTMLFormElement>('#signup-form')!;
      form.addEventListener('submit', async (e) => {
        e.preventDefault();
        const email = form.querySelector<HTMLInputElement>('#email')!.value;
        const password = form.querySelector<HTMLInputElement>('#password')!.value;
        const { user, error } = await signUp(email, password);
        if (error) {
          form.querySelector<HTMLElement>('#error')!.textContent = error.message;
          return;
        }
        form.querySelector<HTMLElement>('#error')!.textContent = user
          ? 'Kayıt başarılı. Giriş yapabilirsiniz.'
          : 'Kayıt alındı. E-postanızı doğrulayın.';
      });
    },
  });
}

export async function renderUserBar(container: HTMLElement) {
  const user = await getSessionUser();
  const bar = document.createElement('nav');
  bar.className = 'userbar';

  if (user) {
    bar.innerHTML = `
      <span>${escapeHtml(user.email ?? '')}</span>
      <button id="logout" class="btn-link">Çıkış</button>`;
    bar.querySelector('#logout')!.addEventListener('click', async () => {
      await signOut();
      window.location.hash = '/';
    });
  } else {
    bar.innerHTML = `<a href="#/giris" data-link>Giriş</a>
      <a href="#/kayit" data-link>Kayıt</a>`;
  }

  container.appendChild(bar);
}

export function escapeHtml(s: string): string {
  return s.replace(/[&<>"']/g, (c) => (
    { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c] ?? c
  ));
}