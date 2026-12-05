import ts from 'typescript';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

// A narrow, fail-closed project policy, not general-purpose taint analysis.
// It deliberately rejects these names even in benign application code.
const forbidden = new Set([
  'eval','Function','dangerouslySetInnerHTML','innerHTML','outerHTML',
  'insertAdjacentHTML','write','writeln','localStorage','sessionStorage',
  'cookie','indexedDB','openDatabase','XMLHttpRequest','WebSocket',
  'EventSource','sendBeacon','Worker','SharedWorker','serviceWorker',
]);
export function inspect(source, filename = 'source.tsx') {
  const tree = ts.createSourceFile(filename,source,ts.ScriptTarget.Latest,true,
    filename.endsWith('.tsx') ? ts.ScriptKind.TSX : ts.ScriptKind.TS);
  const failures = [];
  function issue(node, rule) {
    const loc = tree.getLineAndCharacterOfPosition(node.getStart(tree));
    failures.push({file:filename,line:loc.line+1,rule});
  }
  function walk(node) {
    if (ts.isIdentifier(node) && forbidden.has(node.text)) issue(node,'restricted-api:'+node.text);
    if ((ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node)) && forbidden.has(node.text)) issue(node,'restricted-name:'+node.text);
    if (ts.isCallExpression(node) && node.expression.kind === ts.SyntaxKind.ImportKeyword) issue(node,'dynamic-import');
    if (ts.isJsxAttribute(node) && ['src','href','action','formAction'].includes(node.name.getText(tree))) issue(node,'unreviewed-url-attribute');
    ts.forEachChild(node,walk);
  }
  walk(tree);
  return failures;
}
function scan(dir) {
  return fs.readdirSync(dir,{withFileTypes:true}).flatMap(entry=>{
    const name=path.join(dir,entry.name);
    if(entry.isDirectory()) return scan(name);
    if(entry.isFile() && /\.[jt]sx?$/.test(name)) return inspect(fs.readFileSync(name,'utf8'),name);
    return [];
  });
}
if(process.argv[1] && path.resolve(process.argv[1])===fileURLToPath(import.meta.url)){
  const failures=scan('src');
  if(failures.length){console.error(JSON.stringify(failures,null,2));process.exitCode=1;}
  else console.log('FRONTEND_POLICY_PASS');
}
