import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import {checkDistribution,nativeBinaryEvidence,verifyNativeOrigin} from '../scripts/distribution-evidence.mjs';

test('distribution boundary rejects untracked, modified and native files',()=>{
  const dist={files:[{file:'index.html',sha256:'a'},{file:'assets/app.js',sha256:'b'}]};
  const bundle={outputs:dist.files.map(f=>({...f,file:'dist/'+f.file})),unresolvedModuleIds:[],packages:[{path:'node_modules/react',version:'1'}]};
  const lock={packages:{'node_modules/react':{version:'1'}}};
  checkDistribution(dist,bundle,lock);
  assert.throws(()=>checkDistribution({files:[...dist.files,{file:'assets/tool.node',sha256:'c'}]},bundle,lock));
  assert.throws(()=>checkDistribution({files:[{...dist.files[0],sha256:'changed'},dist.files[1]]},bundle,lock));
  assert.throws(()=>checkDistribution(dist,{...bundle,unresolvedModuleIds:['unknown']},lock));
  assert.throws(()=>checkDistribution(dist,bundle,{packages:{'node_modules/react':{version:'1',dev:true}}}));
  assert.throws(()=>checkDistribution(dist,{...bundle,packages:[{path:'node_modules/unknown',version:'1'}]},lock));
});
test('native binding metadata checks ELF architecture and rejects malformed files',()=>{
  const dir=fs.mkdtempSync(path.join(os.tmpdir(),'wardpanel-native-'));
  try{
    const bytes=Buffer.alloc(80);
    Buffer.from([0x7f,0x45,0x4c,0x46,2,1]).copy(bytes);
    bytes.writeUInt16LE(62,18);
    const name=path.join(dir,'binding.node');
    fs.writeFileSync(name,bytes);
    assert.equal(nativeBinaryEvidence(dir).format,'ELF64 x86-64');
    bytes.writeUInt16LE(183,18);
    fs.writeFileSync(name,bytes);
    assert.throws(()=>nativeBinaryEvidence(dir));
    fs.writeFileSync(name,'not ELF');
    assert.throws(()=>nativeBinaryEvidence(dir));
  }finally{fs.rmSync(dir,{recursive:true,force:true});}
});

test('verified upstream native binary pins reject changed identity and digest',()=>{
  const name='@rolldown/binding-linux-x64-gnu';
  const binary={file:'rolldown-binding.linux-x64-gnu.node',bytes:22309712,sha256:'50b3dd51fed2a8dedf9cd735abc7fef69bf3d6f9a159ba58af06cf8bfc559674'};
  assert.equal(verifyNativeOrigin(name,'1.3.4',binary).artifactId,15120253102);
  assert.throws(()=>verifyNativeOrigin(name,'1.3.5',binary));
  assert.throws(()=>verifyNativeOrigin(name,'1.3.4',{...binary,bytes:1}));
  assert.throws(()=>verifyNativeOrigin(name,'1.3.4',{...binary,sha256:'0'.repeat(64)}));
  assert.throws(()=>verifyNativeOrigin('unknown','1.3.4',binary));
});
