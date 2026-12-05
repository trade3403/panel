import test from 'node:test';
import assert from 'node:assert/strict';
import { checkHealth } from '../src/health.ts';
import { dictionaries, pages } from '../src/i18n.ts';
const json = (body, status=200) => new Response(JSON.stringify(body), {status, headers:{'content-type':'application/json'}});
test('only same-origin GET health endpoint', async () => {
  assert.equal(await checkHealth(async (url, opts) => {
    assert.equal(url, '/healthz'); assert.equal(opts.method, 'GET'); assert.equal(opts.redirect, 'error');
    return json({status:'ok'});
  }), 'online');
});
test('invalid, denied, non-json and unavailable responses fail closed', async () => {
  for (const response of [json({status:'unknown'}), json({status:'ok'},403), new Response('ok'), json(null)]) {
    assert.equal(await checkHealth(async () => response), 'offline');
  }
  assert.equal(await checkHealth(async () => { throw new Error('offline'); }), 'offline');
  assert.equal(await checkHealth(async () => new Response('{', {headers:{'content-type':'application/json'}})), 'offline');
});
test('deadline handles even a non-resolving fetch', async () => {
  assert.equal(await checkHealth(() => new Promise(() => {}), 10), 'offline');
});
test('both dictionaries cover every navigation key', () => {
  assert.deepEqual(Object.keys(dictionaries.en).sort(), Object.keys(dictionaries['zh-CN']).sort());
  for (const language of Object.values(dictionaries)) for (const key of pages) assert.ok(language[key]);
});
