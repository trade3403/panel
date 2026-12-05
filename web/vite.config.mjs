import { defineConfig } from 'vite';
const local = { host: '127.0.0.1', strictPort: true };
const proxy = { '^/healthz$': { target: 'http://127.0.0.1:17800', changeOrigin: false } };
export default defineConfig({
  server: { ...local, port: 5173, proxy },
  preview: { ...local, port: 4173, proxy },
});
