export type ViewParams = Record<string, string>;

export interface View {
  title: string;
  render: (container: HTMLElement, params: ViewParams) => void | Promise<void>;
}

const routes = new Map<string, View>();
let app: HTMLElement | null = null;

export function registerRoute(path: string, view: View) {
  routes.set(path, view);
}

// History API ile yönlendirme: URL'de hash (#) yok.
export function navigate(path: string) {
  history.pushState({}, '', path);
  renderCurrent();
}

export function currentPath(): string {
  const p = location.pathname + location.search;
  return p || '/';
}

export function parsePath(path: string): [string, ViewParams] {
  const [base = '/', query = ''] = path.split('?');
  const params: ViewParams = {};
  for (const pair of query.split('&')) {
    const [k, v] = pair.split('=');
    if (k) params[decodeURIComponent(k)] = v ? decodeURIComponent(v) : '';
  }
  return [base, params];
}

function renderCurrent() {
  if (!app) return;
  const [path, params] = parsePath(currentPath());
  const view = routes.get(path) ?? notFound;
  app.replaceChildren();
  void view.render(app, params);
}

export function startRouter(root: HTMLElement) {
  app = root;
  window.addEventListener('popstate', renderCurrent);

  // Dahili linkler (data-link) History API ile yönlendirilir.
  document.addEventListener('click', (e) => {
    const target = e.target as Element | null;
    const a = target?.closest?.('a[data-link]') as HTMLAnchorElement | null;
    if (!a) return;
    const href = a.getAttribute('href') ?? '';
    if (/^(https?:)?\/\//.test(href) || href.startsWith('mailto:')) return;
    e.preventDefault();
    navigate(href);
  });

  renderCurrent();
}

export const notFound: View = {
  title: 'Bulunamadı',
  render: (container) => {
    container.innerHTML = '<h1>404</h1><a href="/" data-link>← Ana sayfaya dön</a>';
  },
};