import test from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import {validateManifest,upstreamURL,licenseSection,collectCandidates,validatePinnedSource} from '../scripts/notice-evidence.mjs';

test('exact registry identity, version, license, tarball and integrity required',()=>{
  const pkg={name:'is-mobile',version:'5.0.0',license:'MIT'};
  const lock={integrity:'sha512-example',resolved:'https://registry.npmjs.org/is-mobile/-/is-mobile-5.0.0.tgz'};
  const manifest={...pkg,dist:{integrity:lock.integrity,tarball:lock.resolved}};
  validateManifest(manifest,pkg,lock);
  for(const change of [{version:'6.0.0'},{license:'GPL-3.0'},{name:'other'},{dist:{...manifest.dist,integrity:'wrong'}},{dist:{...manifest.dist,tarball:'https://example.org/file'}}]){
    assert.throws(()=>validateManifest({...manifest,...change},pkg,lock));
  }
});
test('upstream lookup is commit-pinned and restricted to exact paths',()=>{
  const commit='a'.repeat(40);
  assert.equal(upstreamURL('is-mobile',commit,'README.md'),'https://raw.githubusercontent.com/juliangruber/is-mobile/'+commit+'/README.md');
  assert.throws(()=>upstreamURL('is-mobile','master','LICENSE'));
  assert.throws(()=>upstreamURL('other',commit,'LICENSE'));
  assert.throws(()=>upstreamURL('is-mobile',commit,'../../other'));
});
test('README license must contain original copyright and permission',()=>{
  const license='## License\nCopyright Example\nPermission is hereby granted\nTHE SOFTWARE IS PROVIDED';
  assert.equal(licenseSection('is-mobile','README.md','Intro\n'+license),license);
  assert.equal(licenseSection('is-mobile','README.md','MIT'),null);
  assert.equal(licenseSection('@ant-design/icons-svg','README.md',license),null);
});
test('notice collection preserves gaps and validates installed text hashes',()=>{
  const bytes=Buffer.from('original notice');
  const digest=crypto.createHash('sha256').update(bytes).digest('hex');
  const bundle={packages:[{path:'node_modules/a',version:'1'},{path:'node_modules/b',version:'2'}]};
  const inventory={installed:[{path:'node_modules/a',name:'a',version:'1',license:'MIT',texts:[{file:'LICENSE',sha256:digest}]},{path:'node_modules/b',name:'b',version:'2',license:'MIT',texts:[]}]};
  const result=collectCandidates(bundle,inventory,()=>bytes,{});
  assert.deepEqual(result.unresolved,['node_modules/b']);
  assert.equal(result.manualReviewRequired,true);
  assert.throws(()=>collectCandidates(bundle,inventory,()=>Buffer.from('changed'),{}));
});

test('pinned exact version, publisher commit and original notice hash cannot drift',()=>{
  const pkg={name:'is-mobile',version:'5.0.0'};
  const manifest={gitHead:'2708dd8f07d91f354a46b8dff3053abb6b840067'};
  const candidate={source:'https://raw.githubusercontent.com/juliangruber/is-mobile/2708dd8f07d91f354a46b8dff3053abb6b840067/README.md',sha256:'66aa9feab8bb39aceebd69f2a357015d57ceab486d3c7a19ff8d3d4110a6d101'};
  validatePinnedSource(pkg,manifest,[candidate]);
  assert.throws(()=>validatePinnedSource({...pkg,version:'5.0.1'},manifest,[candidate]));
  assert.throws(()=>validatePinnedSource(pkg,{gitHead:'a'.repeat(40)},[candidate]));
  assert.throws(()=>validatePinnedSource(pkg,manifest,[]));
  assert.throws(()=>validatePinnedSource(pkg,manifest,[{...candidate,sha256:'b'.repeat(64)}]));
  assert.throws(()=>validatePinnedSource(pkg,manifest,[{...candidate,source:'https://example.org/LICENSE'}]));
});
