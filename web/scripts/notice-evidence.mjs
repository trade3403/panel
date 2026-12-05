import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';

const sha256 = bytes => crypto.createHash('sha256').update(bytes).digest('hex');
const repositories = {
  '@ant-design/icons-svg': 'ant-design/ant-design-icons',
  'is-mobile': 'juliangruber/is-mobile',
};
const upstreamPaths = {
  '@ant-design/icons-svg': ['packages/icons-svg/LICENSE','LICENSE','LICENSE.txt'],
  'is-mobile': ['LICENSE','LICENSE.txt','README.md'],
};
const pins = {
  "@ant-design/icons-svg": {
    "version": "4.6.0",
    "gitHead": "7f2516ac91226d2b41f93b35cb5197c8d94f7189",
    "source": "https://raw.githubusercontent.com/ant-design/ant-design-icons/7f2516ac91226d2b41f93b35cb5197c8d94f7189/LICENSE",
    "sha256": "5d367fb0a07340571542eb4ee8eb1add62d37b71bad6786a57c2e9a86bf76c70"
  },
  "is-mobile": {
    "version": "5.0.0",
    "gitHead": "2708dd8f07d91f354a46b8dff3053abb6b840067",
    "source": "https://raw.githubusercontent.com/juliangruber/is-mobile/2708dd8f07d91f354a46b8dff3053abb6b840067/README.md",
    "sha256": "66aa9feab8bb39aceebd69f2a357015d57ceab486d3c7a19ff8d3d4110a6d101"
  }
};
export function validatePinnedSource(pkg, manifest, candidates) {
  const pin=pins[pkg.name];
  assert.ok(pin,'Unreviewed missing license source '+pkg.name);
  assert.equal(pkg.version,pin.version,'Pinned license version changed');
  assert.equal(manifest.gitHead,pin.gitHead,'Pinned publisher commit changed');
  assert.equal(candidates.length,1,'Expected exactly one pinned license candidate');
  assert.equal(candidates[0].source,pin.source,'Pinned license source changed');
  assert.equal(candidates[0].sha256,pin.sha256,'Pinned license content changed');
}
export function validateManifest(manifest, pkg, lock) {
  assert.equal(manifest.name,pkg.name);
  assert.equal(manifest.version,pkg.version);
  assert.equal(manifest.dist?.integrity,lock.integrity);
  assert.equal(manifest.dist?.tarball,lock.resolved);
  assert.equal(new URL(lock.resolved).origin,'https://registry.npmjs.org');
  assert.equal(manifest.license,pkg.license);
}
export function upstreamURL(name, commit, filename) {
  assert.ok(Object.hasOwn(repositories,name),'Unknown upstream repository');
  assert.match(commit,/^[0-9a-f]{40}$/);
  assert.ok(upstreamPaths[name].includes(filename),'Unexpected upstream path');
  return 'https://raw.githubusercontent.com/'+repositories[name]+'/'+commit+'/'+filename;
}
export function licenseSection(name, filename, text) {
  if (filename === 'README.md') {
    if(name!=='is-mobile')return null;
    const marker='## License';
    const index=text.lastIndexOf(marker);
    if(index<0)return null;
    text=text.slice(index);
  }
  if(!text.includes('Permission is hereby granted') || !text.includes('Copyright') || !text.includes('THE SOFTWARE IS PROVIDED'))return null;
  return text;
}
export function collectCandidates(bundle, inventory, readText, supplemental) {
  const byPath=new Map(inventory.installed.map(p=>[p.path,p]));
  const notices=[];
  const unresolved=[];
  for(const mod of bundle.packages) {
    const pkg=byPath.get(mod.path);
    assert.ok(pkg,'Missing installed dependency '+mod.path);
    assert.equal(pkg.version,mod.version);
    const texts=pkg.texts.map(t=>{
      const bytes=readText(t.sha256);
      assert.equal(sha256(bytes),t.sha256,'License hash mismatch '+mod.path);
      return {source:'installed:'+t.file,sha256:t.sha256,text:bytes.toString('utf8')};
    });
    if(!texts.length && supplemental[mod.path])texts.push(...supplemental[mod.path]);
    if(!texts.length)unresolved.push(mod.path);
    notices.push({path:mod.path,name:pkg.name,version:pkg.version,declaredLicense:pkg.license,texts});
  }
  return {notices,unresolved,manualReviewRequired:true};
}
async function boundedFetch(url,maxBytes) {
  const response=await fetch(url,{redirect:'error',signal:AbortSignal.timeout(12000)});
  if(response.status===404)return null;
  if(!response.ok)throw Error('HTTP '+response.status+' for '+url);
  const reader=response.body.getReader();
  let size=0;const chunks=[];
  try {
    for(;;){
      const {done,value}=await reader.read();
      if(done)break;
      size+=value.length;
      if(size>maxBytes)throw Error('Evidence exceeds byte limit');
      chunks.push(Buffer.from(value));
    }
    return Buffer.concat(chunks);
  }finally{await reader.cancel().catch(()=>{});}
}
async function main(){
  const out='license-evidence';
  const lock=JSON.parse(fs.readFileSync('package-lock.json','utf8'));
  const bundle=JSON.parse(fs.readFileSync(path.join(out,'build-second.json'),'utf8'));
  const inventory=JSON.parse(fs.readFileSync(path.join(out,'inventory.json'),'utf8'));
  const supplemental={};
  const provenance=[];
  for(const mod of bundle.packages.filter(p=>p.missingInstalledLicenseText)){
    const pkg=inventory.installed.find(p=>p.path===mod.path);
    assert.ok(pkg);
    assert.ok(Object.hasOwn(repositories,pkg.name),'New missing license needs review: '+pkg.name);
    const entry=lock.packages[mod.path];
    const url='https://registry.npmjs.org/'+encodeURIComponent(pkg.name)+'/'+encodeURIComponent(pkg.version);
    const bytes=await boundedFetch(url,1024*1024);
    assert.ok(bytes,'Published exact version unavailable');
    const manifest=JSON.parse(bytes);
    validateManifest(manifest,pkg,entry);
    const item={path:mod.path,name:pkg.name,version:pkg.version,registryURL:url,registryIntegrity:manifest.dist.integrity,gitHead:manifest.gitHead??null,repository:manifest.repository??null,candidates:[]};
    // Only use the publisher's exact commit on an explicitly allowed upstream.
    // A missing commit is recorded, never silently replaced by a moving branch.
    if(typeof manifest.gitHead==='string' && /^[0-9a-f]{40}$/.test(manifest.gitHead)){
      for(const filename of upstreamPaths[pkg.name]){
        const source=upstreamURL(pkg.name,manifest.gitHead,filename);
        const data=await boundedFetch(source,512*1024);
        if(!data)continue;
        const text=licenseSection(pkg.name,filename,data.toString('utf8'));
        if(text===null)continue;
        const digest=sha256(Buffer.from(text));
        fs.writeFileSync(path.join(out,'texts',digest+'.txt'),text);
        item.candidates.push({source,sha256:digest,text});
        // Preserve one original license text per package, not a fabricated one.
        break;
      }
    }
    validatePinnedSource(pkg,manifest,item.candidates);
    const localName=pkg.name==='is-mobile'?'is-mobile-v5.0.0-README-LICENSE.txt':'icons-svg-4.6.0-LICENSE.txt';
    const localText=fs.readFileSync(path.join('..','docs','licenses',localName));
    assert.equal(sha256(localText),pins[pkg.name].sha256,'Committed license text differs from pinned source');
    supplemental[mod.path]=item.candidates;
    provenance.push({...item,candidates:item.candidates.map(({source,sha256})=>({source,sha256}))});
  }
  const result=collectCandidates(bundle,inventory,digest=>fs.readFileSync(path.join(out,'texts',digest+'.txt')),supplemental);
  fs.writeFileSync(path.join(out,'published-provenance.json'),JSON.stringify(provenance,null,2));
  fs.writeFileSync(path.join(out,'notice-index.json'),JSON.stringify({manualReviewRequired:true,unresolved:result.unresolved,unresolvedModuleIds:bundle.unresolvedModuleIds,packages:result.notices.map(p=>({...p,texts:p.texts.map(({source,sha256})=>({source,sha256}))}))},null,2));
  assert.deepEqual(bundle.unresolvedModuleIds,[],'Unmapped bundle module');
  assert.deepEqual(result.unresolved,[],'Missing candidate license text');
  assert.equal(provenance.length,Object.keys(pins).length,'Pinned missing-license inventory changed');
  const header='CANDIDATE THIRD-PARTY NOTICES — NOT APPROVED FOR RELEASE\nScope: current mapped JS bundle; manual review and complete distribution inventory required.\n';
  const body=result.notices.map(p=>'\n--- '+p.name+' '+p.version+' ('+p.declaredLicense+') ---\n'+(p.texts.length?p.texts.map(t=>'\nSource: '+t.source+'\nSHA256: '+t.sha256+'\n'+t.text).join('\n'):'UNRESOLVED: no verified text')).join('\n');
  fs.writeFileSync(path.join(out,'CANDIDATE-THIRD-PARTY-NOTICES.txt'),header+body);
  console.log(JSON.stringify({status:'NOTICE_CANDIDATE_NOT_RELEASE_APPROVAL',packages:result.notices.length,unresolved:result.unresolved,unresolvedModuleIds:bundle.unresolvedModuleIds,registryMatched:provenance.length,upstreamCandidates:provenance.filter(p=>p.candidates.length).length}));
}
if(process.argv[1] && path.resolve(process.argv[1])===fileURLToPath(import.meta.url))await main();
