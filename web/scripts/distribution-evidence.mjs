import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';
import {distDigest} from './dist-digest.mjs';
import {validateManifest} from './notice-evidence.mjs';

const nativeNames=['@rolldown/binding-linux-x64-gnu','@rolldown/binding-linux-x64-musl'];
const upstreamCommit='7b6091df36258c6c908243ec15549872275e4413';
const hash=bytes=>crypto.createHash('sha256').update(bytes).digest('hex');
const nativeReference=JSON.parse(fs.readFileSync(new URL('../../docs/evidence/rolldown-v1.3.4-binary-origin.json',import.meta.url),'utf8'));

export function verifyNativeOrigin(name,version,binary){
  const pin=nativeReference.bindings[name];
  assert.ok(pin,'Native tool has no verified reference '+name);
  assert.equal(nativeReference.upstream.commit,upstreamCommit);
  assert.equal(version,pin.version,'Native version changed');
  assert.equal(binary.file,pin.file,'Native filename changed');
  assert.equal(binary.bytes,pin.bytes,'Native byte count changed');
  assert.equal(binary.sha256,pin.sha256,'Native SHA256 differs from verified upstream artifact');
  return {upstreamRun:nativeReference.upstream.workflowRun,upstreamCommit,artifactId:pin.artifactId,archiveSha256:pin.archiveSha256,binarySha256:pin.sha256,method:'verified-upstream-workflow-artifact-binary-match'};
}

export function checkDistribution(dist,bundle,lock){
  assert.ok(dist.files.length>0,'Empty distribution');
  assert.deepEqual(bundle.unresolvedModuleIds,[],'Unmapped module');
  for(const output of dist.files){
    assert.ok(/^(index\.html|assets\/[A-Za-z0-9_.-]+\.(js|css))$/.test(output.file),
      'Unreviewed distribution file '+output.file);
  }
  const built=new Map(bundle.outputs.map(item=>[item.file,item.sha256]));
  assert.equal(built.size,dist.files.length,'Distribution count differs');
  for(const item of dist.files)assert.equal(item.sha256,built.get('dist/'+item.file),'Changed distribution file '+item.file);
  for(const mod of bundle.packages){
    const entry=lock.packages[mod.path];
    assert.ok(entry,'Untracked dependency '+mod.path);
    assert.equal(entry.version,mod.version);
    assert.notEqual(entry.dev,true,'Build-only dependency detected in mapped bundle '+mod.path);
    assert.ok(!mod.path.includes('@rolldown/binding-'),'Native build tool in mapped bundle');
  }
}

async function registryManifest(name,version){
  const url='https://registry.npmjs.org/'+encodeURIComponent(name)+'/'+encodeURIComponent(version);
  const res=await fetch(url,{redirect:'error',signal:AbortSignal.timeout(15000)});
  assert.ok(res.ok,'Registry metadata HTTP '+res.status+' '+name);
  const reader=res.body.getReader();
  const chunks=[];let bytes=0;
  try{
    for(;;){
      const {done,value}=await reader.read();
      if(done)break;
      bytes+=value.byteLength;
      assert.ok(bytes<=1024*1024,'Registry metadata oversized');
      chunks.push(Buffer.from(value));
    }
  }finally{await reader.cancel().catch(()=>{});}
  return {url,data:JSON.parse(Buffer.concat(chunks))};
}

export function nativeBinaryEvidence(dir){
  const files=fs.readdirSync(dir,{withFileTypes:true}).filter(e=>e.isFile()&&e.name.endsWith('.node'));
  assert.equal(files.length,1,'Expected one native binding '+dir);
  const file=files[0].name;
  const full=path.join(dir,file);
  const size=fs.statSync(full).size;
  assert.ok(size>64&&size<=256*1024*1024,'Unexpected native binary size');
  const bytes=fs.readFileSync(full);
  assert.equal(bytes.subarray(0,4).toString('hex'),'7f454c46','Expected ELF');
  assert.equal(bytes[4],2,'Expected 64-bit ELF');
  assert.equal(bytes[5],1,'Expected little-endian ELF');
  assert.equal(bytes.readUInt16LE(18),62,'Expected x86-64 ELF');
  return {file,bytes:size,sha256:hash(bytes),format:'ELF64 x86-64'};
}

async function main(){
  const out='license-evidence';
  const lock=JSON.parse(fs.readFileSync('package-lock.json','utf8'));
  const bundle=JSON.parse(fs.readFileSync(path.join(out,'build-second.json'),'utf8'));
  const inventory=JSON.parse(fs.readFileSync(path.join(out,'inventory.json'),'utf8'));
  const dist=distDigest('dist');
  checkDistribution(dist,bundle,lock);
  const native=[];
  for(const name of nativeNames){
    const dir='node_modules/'+name;
    const entry=lock.packages[dir];
    assert.ok(entry&&entry.dev&&entry.optional);
    assert.equal(entry.version,'1.3.4');
    const pkg=inventory.installed.find(p=>p.path===dir);
    assert.ok(pkg,'Expected installed native tool '+dir);
    const {url,data}=await registryManifest(name,entry.version);
    validateManifest(data,pkg,entry);
    const binary=nativeBinaryEvidence(dir);
    const verifiedOrigin=verifyNativeOrigin(name,entry.version,binary);
    native.push({name,version:entry.version,registryURL:url,integrity:entry.integrity,
      publisherGitHead:data.gitHead??null,publisherCommitMatchesReference:data.gitHead===upstreamCommit,
      upstreamReference:upstreamCommit,license:data.license,binary,verifiedOrigin,devOnly:true,
      inMappedBundle:false,manualNativeTransitiveReviewRequired:true});
  }
  const sourceEvidence=[];
  for(const file of ['rolldown-v1.3.4-LICENSE.txt','rolldown-v1.3.4-THIRD-PARTY-LICENSE.txt']){
    const bytes=fs.readFileSync(path.join('..','docs','licenses',file));
    assert.ok(bytes.length>0,'Empty upstream license evidence');
    sourceEvidence.push({file,sha256:hash(bytes),bytes:bytes.length,upstreamReference:upstreamCommit});
  }
  const record={status:'CANDIDATE_BOUNDARY_VERIFIED_NOT_RELEASE_APPROVAL',manualReviewRequired:true,
    distribution:dist,matchedBundlePackages:bundle.packages.length,
    nativeTools:native,sourceEvidence,
    scope:'Only current web/dist and mapped JS modules; no claim about compiler-inlined or all transitive native code'};
  fs.writeFileSync(path.join(out,'distribution-boundary.json'),JSON.stringify(record,null,2));
  console.log(JSON.stringify({status:record.status,files:dist.files.length,mappedPackages:bundle.packages.length,nativeRegistryMatches:native.length,nativePublisherCommitMatches:native.filter(n=>n.publisherCommitMatchesReference).length,nativeVerifiedArtifactMatches:native.filter(n=>n.verifiedOrigin).length,nativeToolsInMappedBundle:0}));
}
if(process.argv[1]&&path.resolve(process.argv[1])===fileURLToPath(import.meta.url))await main();
