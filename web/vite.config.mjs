import { defineConfig } from 'vite';
const local = { host: '127.0.0.1', strictPort: true };
// This policy applies to the local built preview, not the Vite HMR dev server.
const previewHeaders = {
  'Content-Security-Policy': "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'",
  'X-Content-Type-Options': 'nosniff',
  'X-Frame-Options': 'DENY',
  'Referrer-Policy': 'no-referrer',
  'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
  'Cross-Origin-Resource-Policy': 'same-origin',
  'Cache-Control': 'no-store',
};
const proxy = { '^/healthz$': { target: 'http://127.0.0.1:17800', changeOrigin: false } };
export default defineConfig({
  server: { ...local, port: 5173, proxy },
  preview: { ...local, port: 4173, proxy, headers: previewHeaders },
});
