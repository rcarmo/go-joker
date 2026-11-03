import {join,resolve} from 'node:path';
import {mkdir,readFile,writeFile,mkdtemp,rm} from 'node:fs/promises';
import {isDeepStrictEqual} from 'node:util';
import {extraCases} from './extra-tasks.ts';
import {variants} from './variants.ts';
import {cases,prompt,type Case} from './tasks.ts';
import {projectRoot} from '../../scripts/project-env.ts';
const allCases=[...cases,...extraCases];
const base=resolve(import.meta.dir);
const root=resolve(base,'../..');
const output=join(base,'results');
const languages=['quickjs','joker'] as const;
const sandbox=process.env.EVAL_SANDBOX==='reviewed-local'?false:true;
const quickjs=process.env.QUICKJS_BIN??join(projectRoot,'build/quickjs/qjs');
const joker=process.env.CLI_BIN??join(projectRoot,'build/joker');
function edn(v:any):string{if(v===null)return 'nil';if(Array.isArray(v))return '['+v.map(edn).join(' ')+']';if(typeof v==='object')return '{'+Object.entries(v).map(([k,x])=>`${JSON.stringify(k)} ${edn(x)}`).join(' ')+'}';return JSON.stringify(v);}
// These fixtures use exactly representable expected numbers; no approximate signal data.
export function equivalent(a:any,b:any):boolean{
 if(a===b)return true;
 if(a===null||b===null||typeof a!==typeof b)return false;
 if(typeof a!=='object')return false;
 if(Array.isArray(a)!==Array.isArray(b))return false;
 if(Array.isArray(a))return a.length===b.length&&a.every((x:any,i:number)=>equivalent(x,b[i]));
 const ka=Object.keys(a).sort(),kb=Object.keys(b).sort();return isDeepStrictEqual(ka,kb)&&ka.every(k=>equivalent(a[k],b[k]));
}
export function wrapper(c:Case,language:typeof languages[number],source:string){
 if(language==='quickjs')return `const __routes=${JSON.stringify(c.routes)},__calls=[],__received=[];
function __eq(a,b){if(a===b)return true;if(!a||!b||typeof a!=='object'||typeof b!=='object')return false;if(Array.isArray(a)!==Array.isArray(b))return false;const x=Object.keys(a).sort(),y=Object.keys(b).sort();return x.length===y.length&&x.every((k,i)=>k===y[i]&&__eq(a[k],b[k]));}
function callTool(name,args){__calls.push({name,args:JSON.parse(JSON.stringify(args))});const r=__routes.find(r=>r.name===name&&__eq(r.args,args));if(!r)throw Error('Unexpected tool call '+name+' '+JSON.stringify(args));if(Object.prototype.hasOwnProperty.call(r,'error'))throw Error(r.error);const result=JSON.parse(JSON.stringify(r.result));if(name==='patch_input')__received.push({current:result.current,before:JSON.parse(JSON.stringify(result.current))});return result;}
${source}
const __answer=main();if(__received.some(x=>!__eq(x.current,x.before)))throw Error('Script mutated patch_input current');print(JSON.stringify({value:__answer,calls:__calls}));`;
 return `(require '[joker.json :as json])
(def __routes ${edn(c.routes)})
(def __calls (atom []))
(defn call-tool [name args]
 (swap! __calls conj {"name" name "args" args})
 (let [r (first (filter #(and (= (get % "name") name) (= (get % "args") args)) __routes))]
  (if r (if (contains? r "error") (throw (ex-info (get r "error") {})) (get r "result")) (throw (ex-info (str "Unexpected tool call " name " " args) {})))))
${source}
(println (json/write-string {"value" (main) "calls" @__calls}))
`;
}
async function invoke(c:Case,language:typeof languages[number],source:string,dir:string){
 const path=join(dir,language==='quickjs'?'run.js':'run.joke');await writeFile(path,wrapper(c,language,source));
 const binary=language==='quickjs'?quickjs:joker;
 const program=language==='quickjs'?[binary,'--memory-limit','134217728','--stack-size','1048576',path]:[binary,path];
 const cmd=sandbox?['bwrap','--unshare-all','--die-with-parent','--new-session','--ro-bind','/','/','--dev','/dev','--proc','/proc','--tmpfs','/tmp','--chdir',dir,...program]:program;
 const child=Bun.spawn(['prlimit','--cpu=10','--nofile=64','--','timeout','--signal=KILL','15s',...cmd],{cwd:dir,env:{...process.env,GOMAXPROCS:'2'},stdout:'pipe',stderr:'pipe'});
 const [stdout,stderr,exit]=await Promise.all([new Response(child.stdout).text(),new Response(child.stderr).text(),child.exited]);
 if(exit!==0){const kind=/bwrap:|timeout: failed to run|prlimit:.*failed/.test(stderr)?'infrastructure':/Unexpected tool call|Script mutated/.test(stderr)?'tool-contract':/Parse error|Read error|SyntaxError/.test(stderr)?'parse':exit===137?'termination':'runtime';return {ok:false,kind,exit,error:stderr.slice(0,2500)};}
 try{const actual=JSON.parse(stdout.trim());const ok=equivalent(actual.value,c.expected)&&equivalent(actual.calls,c.expectedCalls);return {ok,kind:ok?'pass':'wrong-answer',exit,actual};}
 catch{return {ok:false,kind:'output-contract',exit,error:'Expected one JSON result, got '+stdout.slice(0,1000)};}
}
const mode=process.argv[2];
if(mode==='import'){
 await mkdir(join(base,'samples'),{recursive:true});for(const g of [...JSON.parse(await readFile(join(base,'generations.json'),'utf8')),...JSON.parse(await readFile(join(base,'extra-generations.json'),'utf8'))]){const file=`${g.task}.${g.language}.a1.${g.language==='quickjs'?'js':'joke'}`;await writeFile(join(base,'samples',file),g.script);if(!await Bun.file(join(base,'samples',`${g.task}.${g.language}.json`)).exists())await writeFile(join(base,'samples',`${g.task}.${g.language}.json`),JSON.stringify({file,attempts:1,model:'github-copilot/gpt-6.1-sol',source:'fresh delegate; no tools used; reviewed before execution'},null,2));}console.log('Imported unedited model responses');
}
else
if(mode==='prompts'){await mkdir(join(base,'prompts'),{recursive:true});for(const c of allCases)for(const l of languages)await writeFile(join(base,'prompts',`${c.id}.${l}.txt`),prompt(c,l));console.log(`Wrote ${allCases.length*2} paired prompts`);}
else if(mode==='judge'){
 const [, , ,id,language,filename]=process.argv;const c=allCases.find(x=>x.id===id);if(!c||!languages.includes(language as any))throw Error('Unknown case/language');
 await mkdir(join(projectRoot,'runs/tool-script-eval'),{recursive:true});const dir=await mkdtemp(join(projectRoot,'runs/tool-script-eval/judge-'));
 try{const result=await invoke(c,language as any,await readFile(filename,'utf8'),dir);console.log(JSON.stringify(result,null,2));}finally{await rm(dir,{recursive:true,force:true});}
}
else if(mode==='quality'){
 await mkdir(output,{recursive:true});await mkdir(join(projectRoot,'runs/tool-script-eval'),{recursive:true});const dir=await mkdtemp(join(projectRoot,'runs/tool-script-eval/quality-'));
 const results:any[]=[];
 try{for(const c of allCases){const pair:any={task:c.id};for(const l of languages){const metadata=JSON.parse(await readFile(join(base,'samples',`${c.id}.${l}.json`),'utf8'));if(!Number.isInteger(metadata.attempts)||metadata.attempts<1||metadata.attempts>3)throw Error('Invalid attempt count');const selected=`${c.id}.${l}.a${metadata.attempts}.${l==='quickjs'?'js':'joke'}`;if(metadata.file!==selected)throw Error('Final source must be last attempt');const source=await readFile(join(base,'samples',selected),'utf8');const attemptResults=[];for(let n=1;n<=metadata.attempts;n++){const attemptSource=await readFile(join(base,'samples',`${c.id}.${l}.a${n}.${l==='quickjs'?'js':'joke'}`),'utf8');const result=await invoke(c,l,attemptSource,dir);attemptResults.push({attempt:n,...result});if(n<metadata.attempts&&!['parse','runtime'].includes(result.kind))throw Error('Repair forbidden on '+result.kind);if(n>=3&&n<metadata.attempts)throw Error('Attempt limit');}const evaluated=[];for(const fixture of [c,...variants(c)]){evaluated.push({fixture:fixture.id,...await invoke(fixture,l,source,dir)});}pair[l]={...metadata,attemptResults,firstShot:attemptResults[0].ok,primaryPassed:attemptResults.at(-1).ok,allPassed:evaluated.every(x=>x.ok),fixtures:evaluated};console.log(c.id,l,evaluated.map(x=>x.kind).join(','));}results.push(pair);}await writeFile(join(output,'quality.json'),JSON.stringify({date:new Date().toISOString(),model:'github-copilot/gpt-6.1-sol',thinking:'provider default (delegate)',sandbox,versions:JSON.parse(await readFile(join(output,'environment.json'),'utf8')),protocol:{tasks:allCases.length,languages:2,maxAttempts:3,retry:'parse/runtime only; no retry on wrong answer',evaluation:'primary fixture determines allowed repairs; final scripts evaluated on two additional held-out fixtures; no performance evaluation',fixturesPerTask:3},results},null,2));}finally{await rm(dir,{recursive:true,force:true});}
}
else if(mode==='selftest'){
 const good={x:[1,2.5,null]};if(!equivalent(good,{x:[1,2.5,null]})||equivalent(good,{x:[1,3,null]})||equivalent({a:1},{a:1,b:2})||equivalent([1,2],[2,1])||equivalent({},{a:null})||equivalent(false,0)||equivalent(null,0)||equivalent([], {})||equivalent({},[])||equivalent([1],{'0':1})||equivalent({a:[]},{a:{}})||equivalent(1,1.00000000001))throw Error('Comparator failure');
 const c=cases[0];await mkdir(join(projectRoot,'runs/tool-script-eval'),{recursive:true});const dir=await mkdtemp(join(projectRoot,'runs/tool-script-eval/test-'));
 try{for(const l of languages){const src=l==='quickjs'?`function main(){let a=[],p=null;do{const r=callTool('list_issues',{cursor:p});a=a.concat(r.items);p=r.nextCursor;}while(p!==null);return [...new Set(a.filter(x=>x.state==='open'&&x.priority>=2).map(x=>x.id))].sort();}`:`(defn main [] (loop [cursor nil ids #{}] (let [page (call-tool "list_issues" {"cursor" cursor}) next-ids (into ids (map #(get % "id") (filter #(and (= (get % "state") "open") (>= (get % "priority") 2)) (get page "items"))))] (if (get page "nextCursor") (recur (get page "nextCursor") next-ids) (vec (sort next-ids))))))`;const r=await invoke(c,l,src,dir);if(!r.ok)throw Error(l+' selftest '+JSON.stringify(r));const bad=await invoke(c,l,l==='quickjs'?'function main(){return [];}':'(defn main [] [])',dir);if(bad.kind!=='wrong-answer')throw Error('judge accepted wrong answer');const syntax=await invoke(c,l,l==='quickjs'?'function main( {':'(defn main [',dir);if(syntax.kind!=='parse')throw Error('parse classifier '+JSON.stringify(syntax));}for(const l of languages){const failureCase:Case={id:'thrown',request:'',routes:[{name:'fail',args:{},result:null,error:'expected tool error'}],expected:0,expectedCalls:[{name:'fail',args:{}}]};const src=l==='quickjs'?`function main(){try{callTool('fail',{});}catch(e){return 0;}}`:`(defn main [] (try (call-tool "fail" {}) (catch coretypes.Error e 0)))`;const r=await invoke(failureCase,l,src,dir);if(!r.ok)throw Error('exception wrapper '+l+' '+JSON.stringify(r));}console.log('Comparator including array/object/exact numbers/missing/null/types, both runtimes, wrong-answer/no-call, parse errors and thrown tool fixtures passed');}finally{await rm(dir,{recursive:true,force:true});}
}else throw Error('Use import|prompts|selftest|judge task language source|quality');
