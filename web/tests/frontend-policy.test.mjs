import test from 'node:test';
import assert from 'node:assert/strict';
import { inspect } from '../scripts/frontend-policy.mjs';
test('restricted APIs, computed literals and dynamic loading are rejected',()=>{
  for(const src of [
    'eval("x")','new Function("x")','element.innerHTML = value',
    'element["outerHTML"] = value','element.insertAdjacentHTML("beforeend",value)',
    'window.localStorage.setItem("item","value")','window["sessionStorage"]',
    'document.cookie = value','new WebSocket(url)','import(url)',
    'const x = <div dangerouslySetInnerHTML={value} />',
    'const x = <a href={url}>link</a>',
  ]) assert.ok(inspect(src).length,src);
});
test('ordinary React expressions and the fixed health endpoint are allowed',()=>{
  assert.deepEqual(inspect('const x = <div>{value}</div>; fetch("/healthz");'),[]);
});
