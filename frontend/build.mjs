import {readFileSync,mkdirSync,writeFileSync} from 'node:fs';
import {fileURLToPath} from 'node:url';
const root=fileURLToPath(new URL('..',import.meta.url));
mkdirSync(new URL('./dist/',import.meta.url),{recursive:true});
const files=['state','api','newspaper-state','newspaper','main'];
writeFileSync(new URL('./dist/app.js',import.meta.url),files.map(name=>readFileSync(`${root}/.superpowers/ui-compiled/${name}.js`,'utf8')).join('\n'));
