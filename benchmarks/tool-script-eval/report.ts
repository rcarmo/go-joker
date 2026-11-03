import {readFile,writeFile} from 'node:fs/promises';
import {join} from 'node:path';
import {cases,prompt} from './tasks.ts';
import {extraCases} from './extra-tasks.ts';
import {variants} from './variants.ts';
const base=import.meta.dir;
const results=JSON.parse(await readFile(join(base,'results/quality.json'),'utf8'));
const data:any={...results,tasks:[...cases,...extraCases].map(c=>({...c,heldOut:variants(c),prompts:{quickjs:prompt(c,'quickjs'),joker:prompt(c,'joker')}})),generations:[],diagnostic:{scored:false,change:'Only replace catch Error with catch coretypes.Error in rollback.joker.a1.joke',outcome:'Primary fixture passed, return value and all 7 ordered calls matched',versions:results.versions,reason:'ns-resolve Error => nil; coretypes.Error => coretypes.Error. docs/DEVELOPER.md and tests/eval/load-file/input.joke use unqualified Error.'}};
for(const pair of results.results)for(const lang of ['quickjs','joker'])for(let n=1;n<=pair[lang].attempts;n++)data.generations.push({task:pair.task,language:lang,attempt:n,script:await readFile(join(base,'samples',`${pair.task}.${lang}.a${n}.${lang==='quickjs'?'js':'joke'}`),'utf8')});
// Working-directory randomness has no bearing on the quality diagnosis.
const clean=JSON.stringify(data,null,2).replace(/\/workspace\/tmp\/go-joker\/runs\/tool-script-eval\/[A-Za-z0-9-]+\/run\.joke/g,'<fixture>/run.joke');
await writeFile(join(base,'results/quality-data.json'),clean+'\n');
console.log('Wrote quality-data.json with exact prompts, fixtures, unedited scripts and attempt outcomes (no timing/memory data).');
