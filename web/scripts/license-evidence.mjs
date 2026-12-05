import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
const lock=JSON.parse(fs.readFileSync('package-lock.json','utf8'));
const out='license-evidence';
fs.mkdirSync(path.join(out,'texts'),{recursive:true});
const inventory=[];
const absent=[];
for(const [name,info] of Object.entries(lock.packages)){
  if(!name)continue;
  if(!fs.existsSync(path.join(name,'package.json'))){
    if(!info.optional)throw Error('Non-optional dependency not installed: '+name);
    absent.push(name);continue;
  }
  const pkg=JSON.parse(fs.readFileSync(path.join(name,'package.json'),'utf8'));
  if(pkg.version!==info.version)throw Error('Installed version mismatch: '+name);
  const texts=[];
  for(const file of fs.readdirSync(name,{withFileTypes:true})){
    if(!file.isFile()||!/^(licen[cs]e|copying|copyright|notice)([._-].*|$)/i.test(file.name))continue;
    const bytes=fs.readFileSync(path.join(name,file.name));
    if(bytes.length>2*1024*1024)throw Error('Oversized license file: '+name);
    const hash=crypto.createHash('sha256').update(bytes).digest('hex');
    fs.writeFileSync(path.join(out,'texts',hash+'.txt'),bytes);
    texts.push({file:file.name,sha256:hash,bytes:bytes.length});
  }
  inventory.push({path:name,name:pkg.name,version:pkg.version,license:pkg.license??null,dev:info.dev===true,texts});
}
const missing=inventory.filter(x=>!x.texts.length).map(x=>({path:x.path,license:x.license,dev:x.dev}));
fs.writeFileSync(path.join(out,'inventory.json'),JSON.stringify({installed:inventory,optionalNotInstalled:absent,missingTexts:missing,manualReviewRequired:true},null,2));
console.log(JSON.stringify({installed:inventory.length,optionalNotInstalled:absent.length,missingTexts:missing.length,status:'LICENSE_INVENTORY_CREATED_NOT_LEGAL_APPROVAL'}));
