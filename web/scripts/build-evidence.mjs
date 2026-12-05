import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import assert from 'node:assert/strict';

const out='license-evidence';
const mode=process.argv[2];
assert.ok(['first','second'].includes(mode));
const hash=bytes=>crypto.createHash('sha256').update(bytes).digest('hex');
function files(dir){
  return fs.readdirSync(dir,{withFileTypes:true}).flatMap(entry=>{
    const file=path.join(dir,entry.name);
    assert.ok(!entry.isSymbolicLink(),'Unexpected symlink: '+file);
    return entry.isDirectory()?files(file):entry.isFile()?[file]:[];
  });
}
const outputs=files('dist').sort().map(file=>({file,sha256:hash(fs.readFileSync(file))}));
assert.ok(outputs.some(item=>item.file==='dist/index.html'));
assert.ok(outputs.some(item=>item.file.endsWith('.js')));
const chunks=JSON.parse(fs.readFileSync(path.join(out,'bundle-modules.json'),'utf8')).chunks;
assert.ok(chunks.length>0&&chunks.some(c=>c.modules.length>0),'Missing module evidence');
const lock=JSON.parse(fs.readFileSync('package-lock.json','utf8'));
const packages=Object.keys(lock.packages).filter(Boolean).sort((a,b)=>b.length-a.length);
const used=new Set(), unresolved=new Set();
for(const chunk of chunks){
  for(const mod of chunk.modules){
    const id=mod.id.replaceAll('\\','/').replace(/^\0/,'');
    const key=packages.find(p=>id===p||id.startsWith(p+'/')||id.includes('/'+p+'/'));
    if(key) used.add(key);
    else if(id.includes('node_modules/')) unresolved.add(id);
  }
}
assert.ok(used.has('node_modules/react'),'Expected React module evidence');
assert.ok(used.has('node_modules/antd'),'Expected Ant Design module evidence');
const inventory=JSON.parse(fs.readFileSync(path.join(out,'inventory.json'),'utf8'));
const missing=new Set(inventory.missingTexts.map(x=>x.path));
const result={outputs,modules:chunks,packages:[...used].sort().map(p=>({path:p,version:lock.packages[p].version,license:lock.packages[p].license,dev:lock.packages[p].dev===true,missingInstalledLicenseText:missing.has(p)})),unresolvedModuleIds:[...unresolved].sort(),manualReviewRequired:true};
const report=JSON.stringify(result,null,2);
const reportFile=path.join(out,'build-'+mode+'.json');
fs.writeFileSync(reportFile,report);
if(mode==='second'){
  const first=JSON.parse(fs.readFileSync(path.join(out,'build-first.json'),'utf8'));
  assert.deepEqual(result.outputs,first.outputs,'Repeated build output differs');
  assert.deepEqual(result.packages,first.packages,'Repeated module inventory differs');
  console.log('WEB_REPEAT_BUILD_IDENTICAL');
}
console.log(JSON.stringify({status:'BUNDLE_INVENTORY_CREATED_NOT_LEGAL_APPROVAL',mode,outputs:outputs.length,packages:used.size,unresolved:unresolved.size,missingTextInBundle:result.packages.filter(p=>p.missingInstalledLicenseText).map(p=>p.path)}));
