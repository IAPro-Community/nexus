// node eng-stats.cjs /tmp/eng-go.json /raiz/web/node_modules/typescript
const fs=require('node:fs'),path=require('node:path'),ts=require(process.argv[3])
const files=JSON.parse(fs.readFileSync(process.argv[2],'utf8'))
const groups=(arr,key)=>{ const m={};for (const item of arr){const k=key(item);m[k]??=[];m[k].push(item)}return m }
const top=(xs,k,n=12)=>[...xs].sort((a,b)=>b[k]-a[k]).slice(0,n)
const summary=xs=>({files:xs.length,lines:xs.reduce((a,b)=>a+b.Lines,0),above400:xs.filter(x=>x.Lines>400).length,above1000:xs.filter(x=>x.Lines>1000).length,largest:top(xs,'Lines').map(x=>[x.Path,x.Lines])})
const fn=files.flatMap(f=>(f.Functions||[]).map(x=>({...x,File:f.Path})))
const prefix='github.com/IAPro-Community/nexus/'
const sdk='github.com/IAPro-Community/IAPro-SDK/'
const packages=Object.entries(groups(files,f=>path.dirname(f.Path))).map(([name,fs])=>({name,files:fs.length,lines:summary(fs).lines,imports:new Set(fs.flatMap(f=>(f.Imports||[]).filter(i=>i.startsWith(prefix))))}))
const go={...summary(files),functions:fn.length,above20:fn.filter(x=>x.BranchScore>20).length,above200lines:fn.filter(x=>x.Lines>200).length,depth6orMore:fn.filter(x=>x.Depth>=6).length,mostBranches:top(fn,'BranchScore'),largestFunctions:top(fn,'Lines',5),packages:packages.length,packageHotspots:top(packages,'lines').map(p=>[p.name,p.files,p.lines,p.imports.size,packages.filter(q=>q.imports.has(prefix+p.name)).length]),sdkFiles:files.filter(f=>f.Imports?.some(i=>i.startsWith(sdk))).length,sdkPackages:[...new Set(files.flatMap(f=>(f.Imports||[]).filter(i=>i.startsWith(sdk))))].sort()}
const names=fs.readdirSync('web/src',{recursive:true}).filter(n=>/\.tsx?$/.test(n)&&!/(\.test|\.spec|\.d)\.tsx?$/.test(n)).sort().map(n=>'web/src/'+n)
const links=new Map(), runtime=new Map(),cross=[],unresolved=[]
const ui=names.map(Path=>{
 const src=fs.readFileSync(Path,'utf8'), tree=ts.createSourceFile(Path,src,ts.ScriptTarget.Latest,true)
 const deps=new Set(),run=new Set()
 links.set(Path,deps);runtime.set(Path,run)
 const visit=node=>{
 let spec,onlyTypes=false
 if (ts.isImportDeclaration(node)||ts.isExportDeclaration(node)){
  spec=node.moduleSpecifier?.text
  onlyTypes=!!(node.importClause?.isTypeOnly||node.isTypeOnly)
 }else if(ts.isCallExpression(node)&&node.expression.kind===ts.SyntaxKind.ImportKeyword)spec=node.arguments[0]?.text
 if(spec?.startsWith('.')&&!/\.(css|scss|json|svg|png)$/.test(spec)){
  let b=path.join(path.dirname(Path),spec)
  const dep=[b,b+'.ts',b+'.tsx',b+'/index.ts',b+'/index.tsx'].find(n=>names.includes(n))
  if(!dep) unresolved.push([Path,spec])
  else{
   deps.add(dep)
   if(!onlyTypes)run.add(dep)
   if(Path.startsWith('web/src/features/')&&dep.startsWith('web/src/features/')&&Path.split('/')[3]!==dep.split('/')[3]&&!/\/index\.tsx?$/.test(dep))cross.push([Path,dep,!!onlyTypes])
  }
 }
 ts.forEachChild(node,visit)
 }
 visit(tree)
 return {Path,Lines:src.replace(/\n$/,'').split('\n').length}
})
const reach=(g,name,out=new Set())=>{if(out.has(name))return out;out.add(name);for(const to of g.get(name)) reach(g,to,out);return out}
const cycles=g=>{const cache=new Map(names.map(n=>[n,reach(g,n)])),seen=new Set(),result=[];for(const a of names){if(seen.has(a))continue;const group=[...cache.get(a)].filter(b=>cache.get(b).has(a));group.forEach(n=>seen.add(n));if(group.length>1)result.push(group)}return result}
const reached=reach(links,'web/src/index.tsx',reach(links,'web/src/nex-v2/index.tsx'))
const web={compiler:ts.version,...summary(ui),featureDeepImports:cross,cyclesAll:cycles(links),cyclesSkipType:cycles(runtime),unresolved,unreached:names.filter(n=>!reached.has(n))}
console.log(JSON.stringify({go,web},null,2))
