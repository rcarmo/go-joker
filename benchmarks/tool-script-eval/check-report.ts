const root=import.meta.dir;
const r=await Bun.file(root+'/results/quality-data.json').json();
if(r.results.length!==10||r.generations.length!==22)throw Error('row count');
for(const [l,expected] of [['quickjs',10],['joker',9]] as const){
 const first=r.results.filter((x:any)=>x[l].firstShot).length;
 const final=r.results.filter((x:any)=>x[l].allPassed).length;
 const fixtures=r.results.flatMap((x:any)=>x[l].fixtures).filter((x:any)=>x.ok).length;
 if(first!==expected||final!==expected||fixtures!==expected*3)throw Error('score mismatch');
 console.log(l,JSON.stringify({first,final,fixtures}));
}
if(r.versions.joker!=='v42.12.4')throw Error('version');
if(r.generations.some((x:any)=>['password','process.env','std.loadFile','shell','ffi/'].some(k=>x.script.includes(k))))throw Error('review source');
if(process.argv.includes('--gist')){
 const g=await Bun.stdin.json();
 for(const [name,path] of [['REPORT.md',root+'/REPORT.md'],['quality-data.json',root+'/results/quality-data.json']]){
  const file=g.files[name];if(!file)throw Error('gist missing '+name);
  const remote=file.truncated?await (await fetch(file.raw_url)).text():file.content;
  if(remote!==await Bun.file(path).text())throw Error('published content differs '+name);
 }
 console.log('Published Markdown report and quality data verified:',g.html_url);
}
console.log('Quality-only counts and 22 generations checked');
