import { headScript } from '@sillarui/preferences';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig, type Plugin } from 'vite';

/** Pone tema, contraste y movimiento antes del primer pintado. Va en un archivo porque la CSP no admite scripts en línea. */
const themeScript = (): Plugin => ({
  name: 'theme-script',
  configureServer(server) {
    server.middlewares.use('/theme.js', (_, res) => res.setHeader('Content-Type', 'text/javascript').end(headScript()));
  },
  generateBundle() {
    this.emitFile({ type: 'asset', fileName: 'theme.js', source: headScript() });
  },
});

const splash = `<style>.boot { position: fixed; inset: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 1rem; background: #0a1715; color: #859c97; font-family: system-ui, sans-serif; } .boot img { animation: bob 1.6s ease-in-out infinite; } @keyframes bob { 50% { transform: translateY(-6px); } } @media (prefers-reduced-motion: reduce) { .boot img { animation: none; } }</style><div class="boot" role="status"><img src="./favicon.svg" alt="" width="72" height="72">Opening the gate…</div>`;

/** La demo es el mismo panel con otra entrada: un Blobgate simulado en el navegador. */
const demoEntry = (): Plugin => ({
  name: 'demo-entry',
  transformIndexHtml: {
    order: 'pre',
    handler: (html) =>
      html
        .replace('/src/main.tsx', '/src/demo/main.tsx')
        .replace('src="/theme.js"', 'src="./theme.js"')
        .replace('<div id="root"></div>', `<div id="root">${splash}</div>`)
        .replace('<title>Blobgate</title>', '<title>Blobgate demo</title>\n    <meta name="robots" content="noindex" />'),
  },
});

export default defineConfig(({ mode }) => {
  const demo = mode === 'demo';
  return {
    plugins: [demo && demoEntry(), themeScript(), react(), tailwindcss()],
    // Rutas relativas: la demo funciona en cualquier carpeta del sitio.
    base: demo ? './' : '/',
    // La CSP solo admite recursos propios, sin data: URIs.
    build: { assetsInlineLimit: 0, outDir: demo ? 'dist-demo' : 'dist', target: 'es2023' },
    server: { proxy: demo ? undefined : { '/api': 'http://127.0.0.1:2562' } },
  };
});
