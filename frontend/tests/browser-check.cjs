const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {pathToFileURL}=require('node:url');
let playwright;
try {playwright=require(process.env.PLAYWRIGHT_MODULE || 'playwright')} catch {
  console.error('Playwright no está disponible. Configura PLAYWRIGHT_MODULE o instala la dependencia de desarrollo antes de ejecutar esta comprobación.');process.exit(1);
}
const root=path.resolve(__dirname,'../..');
const output=path.join(root,'.superpowers/ui-validation');fs.mkdirSync(output,{recursive:true});
const html=fs.readFileSync(path.join(root,'frontend/index.html'),'utf8').replace('/*APP_CSS*/',fs.readFileSync(path.join(root,'frontend/src/styles.css'),'utf8')).replace('/*APP_JS*/',fs.readFileSync(path.join(root,'frontend/dist/app.js'),'utf8'));
const target=path.join(output,'application.html');fs.writeFileSync(target,html);
(async()=>{
 let browser;
 try {
  browser=await playwright.chromium.launch({headless:true,...(process.env.CHROMIUM_EXECUTABLE?{executablePath:process.env.CHROMIUM_EXECUTABLE}:{}),args:['--disable-dev-shm-usage']});
  const page=await browser.newPage({viewport:{width:1280,height:820}});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.addInitScript(()=>{
   const now=new Date().toISOString();
   const categories=[{id:'ecuador',name:'Ecuador',rank:0},{id:'mundo',name:'Mundo y conflictos',rank:1}];
   const sources=[{id:'s',name:'Fuente de prueba',url:'https://example.com/feed',kind:'feed',enabled:true,verified:true}];
   const assignments=[{sourceId:'s',categoryId:'ecuador',rule:{terms:[],topics:['Anime','Manga'],excludeTopics:['Games'],paths:['/news/'],excludePaths:['/news/quizzes/']}}];
   const articles=[{id:'one',title:'Noticia de prueba de Ecuador',url:'https://example.com/one',sourceName:'Fuente de prueba',excerpt:'Extracto',bodyHtml:'<p>Texto original para conservar.</p>',firstSeenAt:now,publishedAt:now,contentKind:'body',categoryIds:['ecuador'],categoryNames:['Ecuador'],saved:false},{id:'two',title:'Noticia de prueba de lectura externa',url:'https://example.com/two',sourceName:'Fuente de prueba',excerpt:'Solo hay un extracto.',bodyHtml:'',firstSeenAt:now,publishedAt:now,contentKind:'excerpt',categoryIds:['ecuador'],categoryNames:['Ecuador'],saved:false}];
   articles.push({id:'world',title:'Noticia de prueba del mundo',url:'https://example.com/world',sourceName:'Fuente de prueba',excerpt:'Mundo',bodyHtml:'<p>Texto de la categoría mundo.</p>',firstSeenAt:now,publishedAt:now,contentKind:'body',categoryIds:['mundo'],categoryNames:['Mundo y conflictos'],saved:false});
   const saved=new Map();let revision=0,holdList=false,releaseList=null;
   window.__holdNextList=()=>{holdList=true;window.__listHeld=false};
   window.__releaseHeldList=()=>{releaseList?.();releaseList=null;window.__listHeld=false};
   window.__fixtureUpdate=()=>{articles[0].bodyHtml='<p>Texto modificado por la fuente.</p>';window.__nativeEvent?.({revision:++revision,kind:'source'})};
   window.webkit={messageHandlers:{native:{postMessage(raw){const r=JSON.parse(raw);let result=null,error='';try{switch(r.method){case 'bootstrap':result={categories,sources,assignments,statuses:[{sourceId:'s',lastSuccessAt:now,errorCode:''}],revision,guardianConfigured:false};break;case 'list':result={items:(r.args.savedOnly?[...saved.values()]:articles).filter(a=>(!r.args.categoryId||a.categoryIds.includes(r.args.categoryId))&&(!r.args.search||a.title.toLowerCase().includes(r.args.search.toLowerCase()))),nextCursor:''};break;case 'article':{const a=r.args.fromSaved?saved.get(r.args.id):articles.find(a=>a.id===r.args.id);result={article:a,sourceName:a.sourceName,notice:'Prueba'};break}case 'save':{const a=articles.find(a=>a.id===r.args.id);a.saved=true;saved.set(a.id,JSON.parse(JSON.stringify(a)));break}case 'unsave':{saved.delete(r.args.id);articles.find(a=>a.id===r.args.id).saved=false;break}case 'setAssignment':{const i=assignments.findIndex(a=>a.sourceId===r.args.sourceId&&a.categoryId===r.args.categoryId);if(i<0)assignments.push(r.args);else assignments[i]=r.args;window.__lastAssignment=r.args;break}case 'open':case 'openLink':break;default:throw new Error('Acción no prevista en esta prueba')}}catch(e){error=e.message}const response=JSON.parse(JSON.stringify({id:r.id,result,error}));const deliver=()=>setTimeout(()=>window.__nativeReceive?.(response),0);if(r.method==='list'&&holdList){holdList=false;window.__listHeld=true;releaseList=deliver}else deliver()}}}};
  });
  await page.goto(pathToFileURL(target).href);
  await page.getByRole('heading',{name:'Noticia de prueba de Ecuador',exact:true,level:1}).waitFor();
  await page.getByRole('button',{name:'Guardar',exact:true}).click();
  await page.locator('[data-action="article"][data-id="one"]').focus();
  await page.keyboard.press('Enter');
  await page.evaluate(()=>window.__fixtureUpdate());
  await page.waitForTimeout(350);
  assert.match(await page.locator('.article-body').innerText(),/Texto original/);
  assert.equal(await page.evaluate(()=>document.activeElement?.getAttribute('data-id')),'one');
  await page.getByRole('button',{name:'Guardadas',exact:true}).click();
  await page.getByRole('heading',{name:'Guardadas',exact:true}).waitFor();
  assert.match(await page.locator('.article-body').innerText(),/Texto original/);
  await page.evaluate(()=>window.__holdNextList());
  await page.getByRole('button',{name:'Mundo y conflictos',exact:true}).click();
  await page.waitForFunction(()=>window.__listHeld);
  await page.evaluate(()=>window.__fixtureUpdate());
  await page.getByRole('heading',{name:'Noticia de prueba del mundo',exact:true,level:1}).waitFor();
  await page.evaluate(()=>window.__releaseHeldList());
  await page.getByRole('button',{name:'Portada',exact:true}).click();
  await page.getByRole('button',{name:/Noticia de prueba de lectura externa/}).click();
  await page.getByRole('heading',{name:'Continúa en el sitio original'}).waitFor();
  await page.getByRole('button',{name:'Personalizar',exact:true}).click();
  await page.getByRole('dialog').waitFor();
  await page.getByRole('tab',{name:'Fuentes',exact:true}).click();
  const rules=page.locator('form[data-form="rules"][data-id="s"]');
  await rules.getByText('Etiquetas del medio y secciones',{exact:true}).click();
  assert.equal(await rules.locator('[name="topics"]').inputValue(),'Anime, Manga');
  await rules.locator('[name="terms"]').fill('anime, manga');
  await rules.locator('[name="excludeTerms"]').fill('quiz');
  await rules.getByRole('button',{name:'Aplicar selección',exact:true}).click();
  await page.waitForFunction(()=>window.__lastAssignment?.rule.excludeTerms?.[0]==='quiz');
  assert.deepEqual(await page.evaluate(()=>window.__lastAssignment.rule),{terms:['anime','manga'],excludeTerms:['quiz'],topics:['Anime','Manga'],excludeTopics:['Games'],paths:['/news/'],excludePaths:['/news/quizzes/']});
  await page.waitForFunction(()=>document.querySelector('form[data-form="rules"] details')?.open);
  await page.getByRole('button',{name:'Listo',exact:true}).click();
  await page.screenshot({path:path.join(output,'desktop-light.png')});
  await page.getByRole('button',{name:'Cambiar tema',exact:true}).click();
  await page.screenshot({path:path.join(output,'desktop-dark.png')});
  for(const width of [1024,760]){await page.setViewportSize({width,height:768});assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth),width)}
  assert.deepEqual(errors,[]);
  console.log('PASS: lector, instantánea guardada, actualización estable, lectura externa, diálogo y anchos de escritorio.');
 } catch(e){console.error('No se completó la comprobación gráfica:',e.message);process.exitCode=1} finally {if(browser)await browser.close()}
})();
