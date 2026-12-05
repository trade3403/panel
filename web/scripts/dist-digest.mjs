import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';

const hash = bytes => crypto.createHash('sha256').update(bytes).digest('hex');
export function distDigest(root) {
  const files=[];
  function walk(dir) {
    for(const entry of fs.readdirSync(dir,{withFileTypes:true})) {
      const full=path.join(dir,entry.name);
      assert.ok(!entry.isSymbolicLink(),'Symlink in dist');
      if(entry.isDirectory())walk(full);
      else {
        assert.ok(entry.isFile(),'Non-regular dist entry');
        files.push({file:path.relative(root,full).split(path.sep).join('/'),sha256:hash(fs.readFileSync(full))});
      }
    }
  }
  walk(root);
  files.sort((a,b)=>a.file<b.file?-1:a.file>b.file?1:0);
  assert.ok(files.some(f=>f.file==='index.html'),'Missing index');
  assert.ok(files.some(f=>f.file.endsWith('.js')),'Missing JavaScript');
  return {sha256:hash(Buffer.from(JSON.stringify(files))),files};
}
if(process.argv[1] && path.resolve(process.argv[1])===fileURLToPath(import.meta.url)){
  console.log(JSON.stringify(distDigest('dist'),null,2));
}
