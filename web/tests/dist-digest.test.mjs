import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {distDigest} from '../scripts/dist-digest.mjs';

test('canonical digest ignores checkout path and creation order, detects tampering',()=>{
  const a=fs.mkdtempSync(path.join(os.tmpdir(),'wardpanel-dist-a-'));
  const b=fs.mkdtempSync(path.join(os.tmpdir(),'wardpanel-dist-b-'));
  try{
    fs.writeFileSync(path.join(a,'index.html'),'index');
    fs.writeFileSync(path.join(a,'app.js'),'app');
    fs.writeFileSync(path.join(b,'app.js'),'app');
    fs.writeFileSync(path.join(b,'index.html'),'index');
    assert.deepEqual(distDigest(a),distDigest(b));
    fs.writeFileSync(path.join(b,'app.js'),'changed');
    assert.notEqual(distDigest(a).sha256,distDigest(b).sha256);
    fs.symlinkSync('app.js',path.join(b,'link.js'));
    assert.throws(()=>distDigest(b),/Symlink/);
  }finally{
    fs.rmSync(a,{recursive:true,force:true});
    fs.rmSync(b,{recursive:true,force:true});
  }
});
