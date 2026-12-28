import {build} from "esbuild";
import {readFile,writeFile,mkdir} from "node:fs/promises";
import {resolve,dirname,join} from "node:path";
import {fileURLToPath} from "node:url";
const here=dirname(fileURLToPath(import.meta.url));
const out=resolve(process.argv[2]??join(here,"dist/launcher.js"));
if(!out.endsWith(".js"))throw Error("launcher output must be a JavaScript file");
await mkdir(dirname(out),{recursive:true});
const result=await build({absWorkingDir:here,entryPoints:["launcher-entry.js"],outfile:out,
  bundle:true,format:"esm",platform:"browser",target:"es2022",minify:true,write:false,metafile:true,
  external:["/assets/*"],define:{"process.env.NODE_ENV":JSON.stringify("production")},legalComments:"eof"});
const allowed=new Set(["/assets/identity-store.mjs","/assets/mobile-launcher.mjs","/assets/notifications.mjs"]);
for(const output of Object.values(result.metafile.outputs))for(const item of output.imports){
  if(item.external&&!allowed.has(item.path))throw Error("unexpected external launcher import");
}
if(result.outputFiles.length!==1)throw Error("unexpected launcher output");
const licenses=[];
for(const name of ["react","react-dom","scheduler","jsqr"]){
  const license=await readFile(join(here,"node_modules",name,"LICENSE"),"utf8");
  licenses.push(name+"\n"+license);
}
await writeFile(out,result.outputFiles[0].text+"\n/* Bundled license notices\n"+licenses.join("\n\n").replaceAll("*/","* /")+"\n*/\n");
console.log("Launcher bundle built");
