import fs from 'node:fs';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
const bytes = fs.readFileSync('package-lock.json');
assert.equal(crypto.createHash('sha256').update(bytes).digest('hex'), '51f00beb459f17b32519a009bb7790686a2548aa3ef1f67a6e2e0f2e0998e8c2');
const lock = JSON.parse(bytes);
const pkg = JSON.parse(fs.readFileSync('package.json', 'utf8'));
assert.equal(lock.lockfileVersion, 3);
assert.deepEqual(lock.packages[''].dependencies, pkg.dependencies);
assert.deepEqual(lock.packages[''].devDependencies, pkg.devDependencies);
const counts = {};
for (const [name, info] of Object.entries(lock.packages)) {
  if (!name) continue;
  assert.ok(name.startsWith('node_modules/') && !info.link, name);
  const source = new URL(info.resolved);
  assert.equal(source.origin, 'https://registry.npmjs.org', name);
  assert.ok(!source.username && !source.password, name);
  assert.match(info.integrity, /^sha512-[A-Za-z0-9+/]+={0,2}$/, name);
  assert.ok(['MIT','BSD-3-Clause','ISC','Apache-2.0','MPL-2.0'].includes(info.license), name);
  if (info.license === 'MPL-2.0' || info.license === 'Apache-2.0') assert.equal(info.dev, true, name);
  counts[info.license] = (counts[info.license] || 0) + 1;
}
assert.equal(Object.keys(lock.packages).length - 1, 118);
console.log(JSON.stringify({status:'LOCK_POLICY_PASS',packages:118,licenses:counts},null,2));
