// Browser regression for the native bridge UI, with synthetic articles only.
const fs=require('node:fs'),path=require('node:path'),assert=require('node:assert/strict');
const {pathToFileURL}=require('node:url');
let playwright;try{playwright=require(process.env.PLAYWRIGHT_MODULE||'playwright')}catch{console.error('Configura PLAYWRIGHT_MODULE para ejecutar las pruebas del periódico.');process.exit(1)}
const root=path.resolve(__dirname,'../..'),out=path.join(root,'.superpowers/ui-validation/newspaper');fs.mkdirSync(out,{recursive:true});
const font=fs.readFileSync(path.join(root,'frontend/assets/newspaper/masthead.ttf')).toString('base64');
const css=fs.readFileSync(path.join(root,'frontend/src/styles.css'),'utf8')+'\n'+fs.readFileSync(path.join(root,'frontend/src/newspaper.css'),'utf8').replace('/*NEWSPAPER_FONT*/',font);
const html=fs.readFileSync(path.join(root,'frontend/index.html'),'utf8').replace('/*APP_CSS*/',css).replace('/*APP_JS*/',fs.readFileSync(path.join(root,'frontend/dist/app.js'),'utf8'));
const target=path.join(out,'application.html');fs.writeFileSync(target,html);
(async()=>{
 let browser;
 try{
  browser=await playwright.chromium.launch({headless:true,...(process.env.CHROMIUM_EXECUTABLE?{executablePath:process.env.CHROMIUM_EXECUTABLE}:{}),args:['--disable-dev-shm-usage']});
  const page=await browser.newPage({viewport:{width:1440,height:1000}}),errors=[],remote=[];
  page.on('pageerror',e=>errors.push(e.message));page.on('request',r=>{if(/^https?:/.test(r.url()))remote.push(r.url())});
  await page.addInitScript(()=>{
   const now='2026-11-06T21:00:00Z',categories=[{id:'ec',name:'Ecuador',rank:0},{id:'world',name:'Mundo',rank:1},{id:'sport',name:'Deportes',rank:3},{id:'chelsea',name:'Chelsea FC',parentId:'sport',rank:7}];
   const sources=[{id:'source',name:'Fuente de prueba',enabled:true,verified:true,kind:'feed',url:'https://example.com/feed'}];
   const article={id:'news',title:'Actualidad de prueba',url:'https://example.com/story',excerpt:'Texto de muestra',bodyHtml:'<p>Texto original.</p>',publishedAt:now,firstSeenAt:now,language:'en',contentKind:'body'};
   const items=Array.from({length:8},(_,i)=>({article:{...article,id:'paper-'+i,title:i===0?'Un titular extenso para comprobar cómo se organiza la primera plana cuando la noticia necesita mucho espacio y sigue siendo legible':'Artículo del periódico '+i,bodyHtml:'<p>Texto completo del artículo '+i+'.</p><p>Un segundo párrafo que forma parte de la misma revisión.</p>'},sourceName:'Fuente de prueba',section:i<4?'Ecuador':i<7?'Mundo':'Chelsea FC',categoryIds:[i<4?'ec':i<7?'world':'chelsea'],imageKey:'',method:'rss',contentHash:'revision-'+i}));
   const edition={id:'edition-1',title:'El Noticiero',createdAt:now,kept:false,selection:{categoryIds:['ec','world'],sourceIds:[],limit:12},items,examined:9,omitted:1};
   const saved=new Map();let holdCreate=false,holdTranslate=false;const delayed=[];window.__paperRequests=[];
   window.__holdPaperCreate=()=>holdCreate=true;window.__holdPaperTranslation=()=>holdTranslate=true;
   window.__releasePaper=()=>{for(const f of delayed.splice(0))f()};
   window.webkit={messageHandlers:{native:{postMessage(raw){const r=JSON.parse(raw);window.__paperRequests.push(r);let result=null,error='';
    switch(r.method){
     case 'bootstrap':result={translationConfigured:true,categories,sources,statuses:[],assignments:[],follows:[],featureCategories:{},revision:0,guardianConfigured:false};break;
     case 'list':result={items:r.args.savedOnly?[...saved.values()]:[{...article,categoryIds:['ec'],categoryNames:['Ecuador'],sourceName:'Fuente de prueba',saved:false}],nextCursor:''};break;
     case 'article':result={article:r.args.fromSaved?(saved.get(r.args.id)||article):article,sourceName:'Fuente de prueba',notice:'Texto de prueba'};break;
     case 'newspaperList':result=[{id:edition.id,title:edition.title,createdAt:edition.createdAt,kept:edition.kept,count:edition.items.length}];break;
     case 'newspaperCreate':case 'newspaperGet':result=edition;break;
     case 'newspaperKeep':edition.kept=r.args.enabled;result={retained:true};break;
     case 'unsave':saved.delete(r.args.id);break;
     case 'newspaperSave':{const item=items.find(i=>i.article.id===r.args.id);saved.set(r.args.id,{...item.article,sourceName:item.sourceName,categoryIds:item.categoryIds,categoryNames:[item.section],saved:true});break;}
     case 'newspaperCancel':case 'newspaperDelete':case 'openLink':break;
     case 'newspaperTranslate':{const item=items.find(x=>x.article.id===r.args.id);result={view:{article:{...item.article,title:'Traducción de '+item.article.title,bodyHtml:'<p>Traducción de la revisión conservada.</p>'},sourceName:item.sourceName,notice:'Traducción'},cached:false,provider:'google'};break;}
     default:error='Método no previsto: '+r.method;
    }
    const response=JSON.parse(JSON.stringify({id:r.id,result,error})),deliver=()=>setTimeout(()=>window.__nativeReceive(response),0);
    if((r.method==='newspaperCreate'&&holdCreate)||(r.method==='newspaperTranslate'&&holdTranslate)){holdCreate=false;holdTranslate=false;delayed.push(deliver)}else deliver();
   }}}};
  });
  await page.goto(pathToFileURL(target).href);await page.getByRole('heading',{name:'Actualidad de prueba',exact:true}).waitFor();
  const paper=page.locator('#newspaper');await page.getByRole('button',{name:'Leer periódico',exact:true}).click();
  await paper.getByRole('heading',{name:'Un momento para leer.',exact:true}).waitFor();
  await paper.locator('input[name=category][value=chelsea]').check();await paper.locator('input[name=source]').check();
  await paper.getByRole('button',{name:'Crear mi edición',exact:true}).click();await paper.getByRole('heading',{name:'El Noticiero',exact:true}).waitFor();
  assert.equal(await paper.locator('[data-np=article].np-story-link').count(),6);assert.match(await paper.innerText(),/Página 1 de 2/);
  const args=await page.evaluate(()=>window.__paperRequests.find(r=>r.method==='newspaperCreate').args);assert.ok(args.selection.categoryIds.includes('chelsea'));assert.ok(args.selection.sourceIds.includes('source'));
  await paper.getByRole('button',{name:'Ver fotografías en color',exact:true}).click();assert.equal(await paper.evaluate(e=>e.classList.contains('np-color')),true);
  await paper.getByRole('button',{name:'Página siguiente',exact:true}).click();assert.match(await paper.innerText(),/Página 2 de 2/);assert.equal(await paper.locator('[data-np=article].np-story-link').count(),2);
  await paper.getByRole('button',{name:'Página anterior',exact:true}).click();await paper.locator('.np-lead [data-np=article]').first().click();
  await paper.locator('.np-article-copy').waitFor();assert.match(await paper.locator('.np-article-copy').innerText(),/Texto completo del artículo 0/);
  const before=await paper.locator('.np-article-copy').evaluate(e=>parseFloat(getComputedStyle(e).fontSize));await paper.getByRole('button',{name:'Aumentar tamaño del texto',exact:true}).click();assert.ok(await paper.locator('.np-article-copy').evaluate(e=>parseFloat(getComputedStyle(e).fontSize))>before);
  await paper.getByRole('button',{name:'Traducir al español',exact:true}).click();await paper.getByRole('button',{name:'Ver original',exact:true}).waitFor();assert.match(await paper.locator('.np-article-copy').innerText(),/Traducción de la revisión/);
  await paper.getByRole('button',{name:'Ver original',exact:true}).click();assert.match(await paper.locator('.np-article-copy').innerText(),/Texto completo/);
  await paper.getByRole('button',{name:'Guardar artículo',exact:true}).click();await paper.getByRole('button',{name:'Artículo guardado',exact:true}).waitFor();
  await page.keyboard.press('Escape');assert.equal(await paper.evaluate(e=>e.open),true);assert.equal(await paper.locator('.np-article-copy').count(),0);
  await paper.getByRole('button',{name:'Conservar edición',exact:true}).click();await paper.getByRole('button',{name:'Quitar conservación de la edición',exact:true}).waitFor();
  await page.screenshot({path:path.join(out,'cover.png'),fullPage:false});
  for(const width of [1024,760,390]){await page.setViewportSize({width,height:900});assert.equal(await paper.evaluate(e=>e.scrollWidth<=e.clientWidth+2),true);await page.screenshot({path:path.join(out,'cover-'+width+'.png'),fullPage:false});}
  await paper.getByRole('button',{name:'Cerrar periódico',exact:true}).click();await page.getByRole('button',{name:'Guardadas',exact:true}).click();await page.locator('#reader-actions [data-action=bookmark]').waitFor();await page.locator('#reader-actions [data-action=bookmark]').click();await page.getByRole('button',{name:'Leer periódico',exact:true}).click();await paper.locator('[data-np=open-edition]').waitFor();await paper.locator('[data-np=open-edition]').click();await paper.getByRole('button',{name:'Quitar conservación de la edición',exact:true}).waitFor();
  await paper.locator('.np-lead [data-np=article]').first().click();await paper.getByRole('button',{name:'Guardar artículo',exact:true}).waitFor();assert.equal(await paper.getByRole('button',{name:'Guardar artículo',exact:true}).isEnabled(),true);await paper.getByRole('button',{name:'Guardar artículo',exact:true}).click();await paper.getByRole('button',{name:'Artículo guardado',exact:true}).waitFor();assert.equal(await page.evaluate(()=>window.__paperRequests.filter(r=>r.method==='newspaperSave').length),2);await page.evaluate(()=>window.__holdPaperTranslation());await paper.getByRole('button',{name:'Traducir al español',exact:true}).click();await paper.getByRole('button',{name:'Volver al periódico',exact:true}).click();await page.evaluate(()=>window.__releasePaper());assert.equal(await paper.locator('.np-article-copy').count(),0);
  await paper.getByRole('button',{name:'Ver ediciones',exact:true}).click();await paper.getByRole('button',{name:'Crear mi edición',exact:true}).waitFor();await page.evaluate(()=>window.__holdPaperCreate());await paper.getByRole('button',{name:'Crear mi edición',exact:true}).click();await paper.getByRole('button',{name:'Cerrar periódico',exact:true}).click();await page.evaluate(()=>window.__releasePaper());assert.equal(await paper.evaluate(e=>e.open),false);
  assert.equal(await page.evaluate(()=>window.__paperRequests.some(r=>r.method==='newspaperCancel')),true);assert.deepEqual(errors,[]);assert.deepEqual(remote,[]);
  console.log('PASS: newspaper modal, combined selection, pagination, reader, text size, color, translation, persistence facade, save, Escape, cancellation, responsive widths, no remote requests.');
 }finally{if(browser)await browser.close()}
})().catch(e=>{console.error('No se completó la comprobación del periódico:',e.message);process.exitCode=1});
