import { defineConfig } from 'vite';

export default defineConfig({
  // GitHub Pages: repo alt dizininde yayınlanabileceği için göreli base.
  base: './',
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/admin': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    target: 'es2019',
    minify: 'esbuild',
  },
});
