// Checked narrow bootstrap synchronisation. Do not serialise the whole runtime.
import {readFileSync,writeFileSync} from 'node:fs';
const file='core/a_generated_bootstrap_payloads.go';
const before=readFileSync(file,'utf8');
const anchor='\tcoretypes.RuntimeTypes = &TYPE';
const install='\tinstallPublicTypeNames()\n';
if(before.split(anchor).length!==2)throw Error('Expected one runtime type installation');
const count=before.split('installPublicTypeNames()').length-1;
if(count>1||(count===1&&!before.includes(install+anchor)))throw Error('Unexpected public type installation placement/count');
const after=before.includes(install+anchor)?before:before.replace(anchor,install+anchor);
if(process.argv.includes('--check')){if(after!==before)throw Error('Public type bootstrap installation missing');}
else writeFileSync(file,after);
