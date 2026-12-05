import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { mkdtemp, readFile, mkdir, writeFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const offline = process.argv.includes('--offline');
const out = 'browser-evidence';
await mkdir(out, {recursive:true});
const profile = await mkdtemp(join(tmpdir(), 'wardpanel-chrome-'));
const browser = spawn('google-chrome', [
  '--headless=new','--no-sandbox','--disable-dev-shm-usage','--no-first-run',
  '--disable-background-networking','--remote-debugging-address=127.0.0.1',
  '--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'
], {stdio:'ignore'});
const pause = ms => new Promise(resolve => setTimeout(resolve,ms));
let socket;
let seq=0;
const pending=new Map();
const checks=[];
async function until(fn, label, ms=15000) {
  const deadline=Date.now()+ms;
  while (Date.now()<deadline) {
    try { const value=await fn(); if(value) return value; } catch {}
    await pause(150);
  }
  throw new Error('Timeout: '+label);
}
function send(method,params={}) {
  const id=++seq;
  return new Promise((resolve,reject)=>{
    const timer=setTimeout(()=>{pending.delete(id);reject(new Error('CDP timeout: '+method));},10000);
    pending.set(id,{resolve:v=>{clearTimeout(timer);resolve(v);},reject:e=>{clearTimeout(timer);reject(e);}});
    socket.send(JSON.stringify({id,method,params}));
  });
}
async function evaluate(expression) {
  const result=await send('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});
  if(result.exceptionDetails) throw new Error('Browser JS exception: '+expression);
  return result.result.value;
}
async function has(text) {
  return evaluate('document.body.innerText.includes('+JSON.stringify(text)+')');
}
async function check(label, fn) {
  await until(fn,label);
  checks.push(label);
  console.log('BROWSER_PASS '+label);
}
async function screenshot(name) {
  const image=await send('Page.captureScreenshot',{format:'png'});
  await writeFile(join(out,name+'.png'),Buffer.from(image.data,'base64'));
}
try {
  const port=await until(async()=>Number((await readFile(join(profile,'DevToolsActivePort'),'utf8')).split('\n')[0]),'Chrome debug port');
  const targets=await until(async()=>{
    const response=await fetch('http://127.0.0.1:'+port+'/json/list');
    const list=await response.json();
    return list.find(x=>x.type==='page'&&x.webSocketDebuggerUrl);
  },'page target');
  const url=new URL(targets.webSocketDebuggerUrl);
  assert.equal(url.hostname,'127.0.0.1');
  socket=new WebSocket(url.href);
  await new Promise((resolve,reject)=>{
    const timer=setTimeout(()=>reject(new Error('websocket open timeout')),5000);
    socket.addEventListener('open',()=>{clearTimeout(timer);resolve();},{once:true});
    socket.addEventListener('error',()=>{clearTimeout(timer);reject(new Error('websocket failed'));},{once:true});
  });
  socket.addEventListener('message',event=>{
    const data=JSON.parse(event.data);
    const item=pending.get(data.id);
    if(!item) return;
    pending.delete(data.id);
    if(data.error) item.reject(new Error(data.error.message)); else item.resolve(data.result);
  });
  await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride',{width:1440,height:900,deviceScaleFactor:1,mobile:false});
  await send('Page.navigate',{url:'http://127.0.0.1:4173/'});
  await check('Chinese overview',()=>has('服务器管理概览'));
  await check(offline?'Backend unavailable':'Backend connected',()=>has(offline?'连接失败':'连接正常'));
  await screenshot(offline?'offline':'desktop-zh');
  if(!offline) {
    await check('No fabricated resource metrics',()=>has('尚未采集'));
    await evaluate("Array.from(document.querySelectorAll('.ant-menu-item')).find(e=>e.innerText.trim()==='网站')?.click()");
    await check('Website placeholder',()=>has('尚未实现'));
    await evaluate("Array.from(document.querySelectorAll('.ant-menu-item')).find(e=>e.innerText.trim()==='概览')?.click()");
    await check('Return overview',()=>has('服务器管理概览'));
    await evaluate("document.querySelector('[aria-label=界面语言]')?.dispatchEvent(new MouseEvent('mousedown',{bubbles:true}))");
    // Ant Design opens its selector on the parent selection surface.
    if(!(await evaluate("!!Array.from(document.querySelectorAll('.ant-select-dropdown:not(.ant-select-dropdown-hidden) .ant-select-item-option')).find(e=>e.innerText.trim()==='English')"))) {
      await evaluate("document.querySelector('.top .ant-select-selector, .top .ant-select')?.dispatchEvent(new MouseEvent('mousedown',{bubbles:true}))");
    }
    await check('English option visible',()=>evaluate("!!Array.from(document.querySelectorAll('.ant-select-dropdown:not(.ant-select-dropdown-hidden) .ant-select-item-option')).find(e=>e.innerText.trim()==='English')"));
    await evaluate("Array.from(document.querySelectorAll('.ant-select-dropdown:not(.ant-select-dropdown-hidden) .ant-select-item-option')).find(e=>e.innerText.trim()==='English')?.click()");
    await check('English overview',()=>has('Server overview'));
    await check('English document language',()=>evaluate("document.documentElement.lang==='en'"));
    await screenshot('desktop-en');
    await send('Emulation.setDeviceMetricsOverride',{width:390,height:844,deviceScaleFactor:1,mobile:true});
    await check('Mobile navigation visible',()=>evaluate("getComputedStyle(document.querySelector('.mobile-nav')).display!=='none'"));
    await check('No horizontal overflow',()=>evaluate('document.documentElement.scrollWidth<=window.innerWidth+1'));
    await screenshot('mobile-en');
  }
  await writeFile(join(out,offline?'offline.json':'online.json'),JSON.stringify({offline,checks},null,2));
} finally {
  socket?.close();
  for(const item of pending.values()) item.reject(new Error('Browser closed'));
  browser.kill('SIGTERM');
  await Promise.race([new Promise(resolve=>browser.once('exit',resolve)),pause(1500)]);
  if(browser.exitCode===null) browser.kill('SIGKILL');
  await rm(profile,{recursive:true,force:true,maxRetries:5,retryDelay:200});
}
