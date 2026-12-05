import { writeFileSync, mkdirSync } from 'node:fs';
import { resolve, relative } from 'node:path';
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
// Build-only provenance inventory. Module identifiers are evidence, not a license verdict.
const bundleEvidence = {
  name: 'wardpanel-bundle-evidence',
  apply: 'build',
  generateBundle(_options, bundle) {
    if (process.env.WARDPANEL_BUILD_EVIDENCE !== '1') return;
    const root = resolve('.');
    const chunks = Object.values(bundle).filter(item => item.type === 'chunk').map(chunk => ({
      file: chunk.fileName,
      modules: Object.entries(chunk.modules).filter(([, info]) => info.renderedLength > 0)
        .map(([id, info]) => ({
          id: id.startsWith(root + '/') ? relative(root,id) : id.startsWith('\0') ? id : id.replaceAll(root, '.'),
          renderedLength: info.renderedLength,
        })).sort((a,b)=>a.id.localeCompare(b.id)),
    })).sort((a,b)=>a.file.localeCompare(b.file));
    mkdirSync('license-evidence',{recursive:true});
    writeFileSync('license-evidence/bundle-modules.json',JSON.stringify({chunks},null,2));
  },
};
export default defineConfig({
  plugins: [bundleEvidence],
  server: { ...local, port: 5173, proxy },
  preview: { ...local, port: 4173, proxy, headers: previewHeaders },
});
