export type ViewParams = Record<string, string>;

export interface View {
  title: string;
  render: (container: HTMLElement, params: ViewParams) => void | Promise<void>;
}

const routes = new Map<string, View>();

export function registerRoute(path: string, view: View) {
  routes.set(path, view);
}

export function navigate(path: string) {
  window.location.hash = path;
}

export function currentPath(): string {
  const hash = window.location.hash.replace(/^#/, '');
  return hash || '/';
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

export function startRouter(app: HTMLElement) {
  window.addEventListener('hashchange', () => render(app));
  render(app);

  function render(container: HTMLElement) {
    const [path, params] = parsePath(currentPath());
    const view = routes.get(path) ?? notFound;
    container.replaceChildren();
    void view.render(container, params);
  }
}

export const notFound: View = {
  title: 'Bulunamadı',
  render: (container) => {
    container.innerHTML = '<h1>404</h1><a href="#/">← Ana sayfaya dön</a>';
  },
};