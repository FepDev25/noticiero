namespace NewspaperUI {
  const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;
  const esc = (x: unknown) => String(x ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]!));
  const svg = (name: string) => `<svg aria-hidden="true"><use href="#i-${name}"></use></svg>`;
  let state: NewsBootstrap, edition: NewspaperEdition|null = null, archive: NewspaperSummary[] = [];
  let generation = 0, buildingToken = '', view: 'selection'|'edition' = 'selection', page = 0, section = '', articleID = '', color = false, expanded = false, size = 19;
  let requested: NewspaperSelection = {categoryIds: [], sourceIds: [], limit: 12};
  let trigger: HTMLElement|null = null, coverScroll = 0, pendingAction = false;
  const images = new Map<string, string>(), loadingImages = new Set<string>(), savedItems = new Set<string>();
  const translated = new NewsState.TranslationState<NewsView>();
  let transientError = '', translationToken = '';
  const dialog = () => $('newspaper') as HTMLDialogElement;
  const date = (stamp: string, short = false) => new Date(stamp).toLocaleDateString('es-EC', short ? {day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'} : {weekday:'long',day:'numeric',month:'long',year:'numeric'});
  const message = (text: string) => { $('np-message').textContent = text; };
  function resetTranslation(): void {
    const token=translationToken;translationToken='';if(token)void NewsAPI.call('newspaperCancel',{token}).catch(()=>{});translated.reset();
  }
  function rememberSelection(): void {
    const form=$<HTMLFormElement>('np-selection-form');if(!form)return;
    const data=new FormData(form);requested={categoryIds:data.getAll('category').map(String),sourceIds:data.getAll('source').map(String),limit:Number(data.get('limit'))};
  }
  function backToCover(): void {
    const id=articleID;articleID='';resetTranslation();render(true);$('np-scroll').scrollTop=coverScroll;
    [...dialog().querySelectorAll<HTMLButtonElement>('[data-np="article"]')].find(b=>b.dataset.id===id)?.focus({preventScroll:true});
  }
  function selectionForm(): string {
    const checked = (id: string, ids: string[]) => ids.includes(id) ? 'checked' : '';
    const cats = NewsState.categoryTree(state.categories).flatMap(b => [b.category,...b.children]);
    return `<div class="np-selection"><div class="np-intro"><span class="np-kicker">Tu edición personal</span><h2 id="np-heading" tabindex="-1">Un momento para leer.</h2><p>Elige qué quieres llevar al periódico. Prepararemos una edición con artículos completos que podrás conservar.</p></div><form id="np-selection-form"><div class="np-options"><fieldset><legend>Tus temas</legend>${cats.map(c => `<label class="${c.parentId ? 'np-child' : ''}"><input type="checkbox" name="category" value="${esc(c.id)}" ${checked(c.id,requested.categoryIds)}>${esc(c.name)}</label>`).join('') || '<p>Agrega temas desde Personalizar.</p>'}</fieldset><fieldset><legend>También incluir estas fuentes</legend><p class="np-help">Se suman a los temas que elijas.</p><div class="np-source-options">${state.sources.filter(s=>s.enabled).map(s => `<label><input type="checkbox" name="source" value="${esc(s.id)}" ${checked(s.id,requested.sourceIds)}>${esc(s.name)}</label>`).join('') || '<p>Activa fuentes desde Personalizar.</p>'}</div></fieldset></div><div class="np-create-actions"><label>Extensión de la edición<select name="limit">${[6,12,18,24].map(n=>`<option value="${n}" ${requested.limit===n?'selected':''}>Hasta ${n} artículos</option>`).join('')}</select></label><button class="np-primary" type="submit" ${buildingToken?'disabled':''}>${buildingToken?'Preparando tu periódico…':'Crear mi edición'}</button>${buildingToken?'<button type="button" data-np="cancel-build">Cancelar preparación</button>':''}</div><p class="np-help">Solo entran artículos con texto completo disponible. Las noticias sin fotografía también tienen su lugar. La edición queda fija mientras lees.</p><p class="np-form-error" role="status">${esc(transientError)}</p></form><section class="np-archive" aria-label="Tus ediciones"><h3>Tu hemeroteca</h3><p class="np-help">Las conservadas se quedan. También guardamos tus tres ediciones recientes sin conservar.</p>${archive.length ? archive.map(e=>`<div class="np-archive-row"><button data-np="open-edition" data-id="${esc(e.id)}"><strong>${esc(date(e.createdAt,true))}</strong><span>${e.count} artículos${e.kept?' · Conservada':''}</span></button><button data-np="delete-edition" data-id="${esc(e.id)}" aria-label="Eliminar edición del ${esc(date(e.createdAt,true))}">Eliminar</button></div>`).join('') : '<p>Aquí encontrarás tus próximas lecturas.</p>'}</section></div>`;
  }
  function toolbar(): string {
    return `<header class="np-workbar"><div class="np-appmark">${svg('news')}<strong>Mi Noticiero</strong><span>Tu periódico</span></div><div class="np-work-actions">${edition&&view==='edition'?`<button data-np="selection" aria-label="Ver ediciones">${svg('back')}<span>Ediciones</span></button><button data-np="color" aria-pressed="${color}" aria-label="${color?'Ver fotografías en tinta':'Ver fotografías en color'}">◐ <span>${color?'Fotos en tinta':'Fotos en color'}</span></button><button data-np="keep" aria-label="${edition.kept?'Quitar conservación de la edición':'Conservar edición'}" aria-pressed="${edition.kept}" ${pendingAction?'disabled':''}>${svg(edition.kept?'check':'save')}<span>${edition.kept?'Edición conservada':'Conservar edición'}</span></button>`:''}<button data-np="expand" aria-pressed="${expanded}" aria-label="${expanded?'Restaurar tamaño del periódico':'Ampliar periódico a toda la ventana'}">${expanded?'↙':'↗'}<span>${expanded?'Restaurar':'Ampliar'}</span></button><button data-np="close" class="np-close" aria-label="Cerrar periódico">✕</button></div></header>`;
  }
  function snippet(item: NewspaperItem): string {
    const el = document.createElement('div'); el.innerHTML = item.article.bodyHtml;
    const text = (item.article.excerpt || el.querySelector('p')?.textContent || el.textContent || '').replace(/\s+/g,' ').trim();
    if (text.length <= 260) return text;
    return text.slice(0,260).replace(/\s+\S*$/,'')+'…';
  }
  function photograph(item: NewspaperItem, small = false): string {
    if (!item.imageKey) return '';
    const src = images.get(item.imageKey);
    return `<figure class="np-figure"><div class="np-photo-frame ${small?'np-small-photo':''}"><img class="np-photo" data-np-image="${esc(item.imageKey)}" ${src?`src="${esc(src)}"`:''} alt="${esc(item.imageCaption || item.article.title)}" ${src?'':'hidden'}></div><figcaption>${esc(item.imageCredit || item.imageCaption || 'Imagen de la publicación original · '+item.sourceName)}</figcaption></figure>`;
  }
  function storyButton(item: NewspaperItem, tag = 'h3'): string {
    return `<button class="np-story-link" data-np="article" data-id="${esc(item.article.id)}"><${tag}>${esc(item.article.title)}</${tag}></button>`;
  }
  function byline(item: NewspaperItem): string { return `<div class="np-byline">${esc(item.sourceName)}${item.article.language?' · '+esc(item.article.language):''}</div>`; }
  function cover(): string {
    if (!edition) return '';
    const all = edition.items.filter(i => !section || i.section===section), pages = NewspaperState.pages(all);
    page = Math.min(Math.max(page,0),Math.max(0,pages.length-1));
    const layout = NewspaperState.compose(pages[page] || []), lead = layout.lead;
    const sections = [...new Set(edition.items.map(i=>i.section))];
    const sources = [...new Set(edition.items.map(i=>i.sourceName))];
    const issue = edition.id.slice(0,6).toUpperCase();
    return `<div class="np-caption">Un momento para leer. Esta edición permanece tal como la abriste.</div><div class="np-paper"><header class="np-masthead"><div class="np-mast-note"><strong>El mundo, a tu ritmo.</strong><span class="np-little-rule"></span>Una selección personal<br>para leer sin prisa.</div><div><h1>El Noticiero</h1><p>Ecuador, el mundo y todo lo que te mueve</p></div><div class="np-mast-note"><strong>Edición personal</strong><span class="np-little-rule"></span>${esc(sources.slice(0,3).join(' · '))}${sources.length>3?`<br>y ${sources.length-3} fuentes más`:''}</div></header><div class="np-dateline"><span>${esc(date(edition.createdAt))}</span><span>Hecho para tu curiosidad</span><span>Edición ${issue}</span></div><nav class="np-sections" aria-label="Secciones del periódico"><button data-np="section" data-id="" aria-pressed="${!section}">Portada</button>${sections.map(s=>`<button data-np="section" data-id="${esc(s)}" aria-pressed="${s===section}">${esc(s)}</button>`).join('')}</nav><div class="np-edition-heading"><h2 id="np-heading" tabindex="-1">${esc(section || 'La edición de hoy')}</h2><span>${edition.items.length} artículos · ${sources.length} fuentes</span></div>${lead?`<div class="np-front-grid ${layout.briefs.length?'np-with-briefs':''} ${layout.secondary?'np-with-secondary':''}">${layout.briefs.length?`<aside class="np-column-left"><div class="np-index-title">En estas páginas</div>${layout.briefs.map(i=>`<article class="np-brief"><div class="np-kicker">${esc(i.section)}</div>${storyButton(i)}<p>${esc(snippet(i))}</p>${byline(i)}</article>`).join('')}<div class="np-issue-stamp"><b>Una edición para guardar</b>Las noticias cambian.<br>Estas páginas se quedan.</div></aside>`:''}<article class="np-lead ${lead.article.title.length>100?'np-long-title':''}"><div class="np-kicker">${esc(lead.section)}</div>${storyButton(lead,'h2')}${photograph(lead)}${byline(lead)}<p class="np-lead-excerpt">${esc(snippet(lead))}</p><button class="np-read-link" data-np="article" data-id="${esc(lead.article.id)}">Leer el artículo completo</button></article>${layout.secondary?`<aside class="np-column-right"><article><div class="np-kicker">${esc(layout.secondary.section)}</div>${photograph(layout.secondary,true)}${storyButton(layout.secondary)}<p>${esc(snippet(layout.secondary))}</p>${byline(layout.secondary)}<button class="np-read-link" data-np="article" data-id="${esc(layout.secondary.article.id)}">Seguir leyendo</button></article></aside>`:''}</div>${layout.bottom.length?`<section class="np-underfold" aria-label="Más lecturas">${layout.bottom.map(i=>`<article><div class="np-kicker">${esc(i.section)}</div>${storyButton(i)}<p>${esc(snippet(i))}</p>${byline(i)}<button class="np-read-link" data-np="article" data-id="${esc(i.article.id)}">Seguir leyendo</button></article>`).join('')}</section>`:''}`:'<p>No hay artículos en esta sección.</p>'}<footer class="np-page-end"><span>El Noticiero · Tu edición personal</span><nav aria-label="Páginas de la edición"><button data-np="previous" ${page===0?'disabled':''} aria-label="Página anterior">←</button><span>Página ${page+1} de ${Math.max(1,pages.length)}</span><button data-np="next" ${page>=pages.length-1?'disabled':''} aria-label="Página siguiente">→</button></nav><span>${esc(section || 'Primera plana')}</span></footer>${edition.omitted?`<p class="np-exclusions">${edition.omitted} ${edition.omitted===1?'candidato no entró':'candidatos no entraron'}: texto no verificable, acceso no disponible o formato en directo. Se conservan los artículos completos de esta edición.</p>`:''}</div>`;
  }
  function reading(): string {
    const item = edition?.items.find(i=>i.article.id===articleID); if (!item) return '';
    const a = translated.showing && translated.value ? translated.value.article : item.article;
    return `<div class="np-paper np-reader-paper"><div class="np-reader-brand">El Noticiero</div><div class="np-reader-tools"><button data-np="back">← Volver al periódico</button><div><button data-np="smaller" aria-label="Reducir tamaño del texto">A−</button><button data-np="larger" aria-label="Aumentar tamaño del texto">A+</button><button data-np="save-article" ${savedItems.has(articleID)||pendingAction?'disabled':''}>${savedItems.has(articleID)?'Artículo guardado':'Guardar artículo'}</button><button data-np="translate" ${translated.pending?'disabled aria-busy="true"':''}>${translated.pending?'Traduciendo…':translated.showing?'Ver original':'Traducir al español'}</button></div></div><article class="np-reading"><div class="np-kicker">${esc(item.section)}</div><h2 id="np-heading" tabindex="-1">${esc(a.title)}</h2>${byline(item)}${translated.showing?'<p class="np-translation-label">Traducción al español · Google Cloud Translation</p>':''}${photograph(item)}<div class="np-article-copy" style="font-size:${size}px">${a.bodyHtml}</div><footer class="np-reader-foot"><button data-np="original">${svg('out')}Visitar la publicación original</button><button data-np="back">Volver al periódico</button></footer></article></div>`;
  }
  function render(focusHeading = false): void {
    const root = dialog(), active = document.activeElement as HTMLElement|null;
    const key = active && root.contains(active) ? {action:active.dataset.np,id:active.dataset.id,name:active.getAttribute('name'),value:(active as HTMLInputElement).value} : null;
    const oldScroll = $('np-scroll')?.scrollTop || 0;
    root.classList.toggle('np-expanded',expanded);root.classList.toggle('np-color',color);
    root.innerHTML = `${toolbar()}<div class="np-scroll" id="np-scroll">${view==='selection'?selectionForm():articleID?reading():cover()}</div><div class="np-message" id="np-message" role="status" aria-live="polite"></div>`;
    $('np-scroll').scrollTop = focusHeading ? 0 : oldScroll;
    if (focusHeading) $('np-heading')?.focus({preventScroll:true});
    else if(key) [...root.querySelectorAll<HTMLElement>('button,input,select')].find(el=>key.action ? el.dataset.np===key.action&&el.dataset.id===key.id : key.name&&el.getAttribute('name')===key.name&&(el as HTMLInputElement).value===key.value)?.focus({preventScroll:true});
    void hydrateImages();
  }
  async function hydrateImages(): Promise<void> {
    if (!edition || !dialog().open) return;
    const id=edition.id, token=generation;
    const keys=[...new Set([...dialog().querySelectorAll<HTMLElement>('[data-np-image]')].map(n=>n.dataset.npImage!))];
    for (const key of keys) {
      if (images.has(key) || loadingImages.has(key)) continue;
      loadingImages.add(key);
      try {
        const image=await NewsAPI.call<NewspaperImage>('newspaperImage',{id,imageKey:key});
        if (token!==generation || edition?.id!==id || !dialog().open) return;
        if (!/^data:image\/(?:jpeg|png|webp|gif);base64,[A-Za-z0-9+/=]+$/.test(image.dataUrl)) throw Error('Imagen local inválida');
        images.set(key,image.dataUrl);
        dialog().querySelectorAll<HTMLImageElement>('[data-np-image]').forEach(el=>{if(el.dataset.npImage===key){el.src=image.dataUrl;el.hidden=false;}});
      } catch { if(token===generation && dialog().open)dialog().querySelectorAll<HTMLElement>('[data-np-image]').forEach(el=>{if(el.dataset.npImage===key){const frame=el.parentElement;if(frame)frame.textContent='Imagen no disponible';}}); }
      finally { loadingImages.delete(key); }
    }
  }
  function cancelBuild(): void { const token=buildingToken;buildingToken='';generation++;if(token)void NewsAPI.call('newspaperCancel',{token}).catch(()=>{}); }
  export async function open(bootstrap: NewsBootstrap, category = ''): Promise<void> {
    state=bootstrap;trigger=document.activeElement as HTMLElement;cancelBuild();edition=null;articleID='';view='selection';resetTranslation();transientError='';images.clear();loadingImages.clear();
    const valid=new Set(state.categories.map(c=>c.id));requested.categoryIds=requested.categoryIds.filter(id=>valid.has(id));requested.sourceIds=requested.sourceIds.filter(id=>state.sources.some(s=>s.id===id&&s.enabled));
    if (!requested.categoryIds.length&&!requested.sourceIds.length) requested.categoryIds=category?[category]:state.categories.filter(c=>!c.parentId).slice(0,2).map(c=>c.id);
    savedItems.clear();archive=[];dialog().showModal();render(true);const token=generation;
    try { const result=await NewsAPI.call<NewspaperSummary[]>('newspaperList');if(token===generation&&dialog().open){archive=result;render();} } catch(e){if(token===generation)message(e instanceof Error?e.message:'No se pudo abrir la hemeroteca.');}
  }
  async function create(form: HTMLFormElement): Promise<void> {
    if(buildingToken)return;rememberSelection();
    if(!requested.categoryIds.length&&!requested.sourceIds.length){message('Elige al menos un tema o una fuente.');return;}
    const token=++generation;buildingToken='edition-'+Date.now()+'-'+token;transientError='';render();
    try { const result=await NewsAPI.call<NewspaperEdition>('newspaperCreate',{token:buildingToken,selection:requested});if(token!==generation||!dialog().open)return;buildingToken='';edition=result;page=0;section='';articleID='';view='edition';images.clear();loadingImages.clear();render(true); }
    catch(e){if(token===generation&&dialog().open){buildingToken='';transientError=e instanceof Error?e.message:'No se pudo preparar la edición.';render();}}
  }
  async function loadEdition(id: string): Promise<void> {
    cancelBuild();const token=generation;message('Abriendo edición…');
    try {const result=await NewsAPI.call<NewspaperEdition>('newspaperGet',{id});if(token!==generation||!dialog().open)return;edition=result;view='edition';articleID='';section='';page=0;resetTranslation();images.clear();loadingImages.clear();render(true);}catch(e){if(token===generation)message(e instanceof Error?e.message:'No se pudo abrir la edición.');}
  }
  async function translate(): Promise<void> {
    const item=edition?.items.find(i=>i.article.id===articleID);if(!item||!edition||translated.pending)return;
    if(translated.showing){translated.showing=false;render();return;}
    if(translated.value){translated.showing=true;render();return;}
    const target=edition.id+':'+articleID, token=translated.begin(target), originalEdition=edition.id, originalID=articleID, gen=generation;translationToken='translation-'+Date.now()+'-'+token+'-'+gen;const requestToken=translationToken;render();
    try {const result=await NewsAPI.call<NewsTranslation>('newspaperTranslate',{editionId:originalEdition,id:originalID,contentHash:item.contentHash,token:requestToken});if(gen!==generation||!dialog().open||!translated.apply(token,(edition?.id||'')+':'+articleID,result.view))return;render();}
    catch(e){if(gen===generation&&translated.fail(token,(edition?.id||'')+':'+articleID)){render();message(e instanceof Error?e.message:'No se pudo traducir.');}}
    finally{if(translationToken===requestToken)translationToken='';}
  }
  async function click(event: MouseEvent): Promise<void> {
    const element=event.target as Element;
    const link=element.closest<HTMLAnchorElement>('.np-article-copy a[href]');if(link){event.preventDefault();try{await NewsAPI.call('openLink',{url:link.getAttribute('href')})}catch(e){message(String(e))};return;}
    const b=element.closest<HTMLButtonElement>('button[data-np]');if(!b||b.disabled)return;
    const action=b.dataset.np;
    try {
      switch(action){
        case 'close':dialog().close();break;
        case 'expand':expanded=!expanded;render();break;
        case 'color':color=!color;render();break;
        case 'cancel-build':cancelBuild();render();message('Preparación cancelada.');break;
        case 'selection':cancelBuild();articleID='';resetTranslation();view='selection';archive=await NewsAPI.call<NewspaperSummary[]>('newspaperList');if(dialog().open)render(true);break;
        case 'open-edition':await loadEdition(b.dataset.id!);break;
        case 'delete-edition':{const id=b.dataset.id!;if(!confirm('¿Eliminar esta edición y su copia local? Las noticias guardadas por separado se conservan.'))break;await NewsAPI.call('newspaperDelete',{id});archive=archive.filter(e=>e.id!==id);render();break;}
        case 'section':section=b.dataset.id||'';page=0;render(true);break;
        case 'previous':page--;render(true);break;
        case 'next':page++;render(true);break;
        case 'article':coverScroll=$('np-scroll').scrollTop;articleID=b.dataset.id!;resetTranslation();render(true);break;
        case 'back':backToCover();break;
        case 'smaller':size=Math.max(16,size-1);render();break;
        case 'larger':size=Math.min(26,size+1);render();break;
        case 'translate':await translate();break;
        case 'original':{const item=edition?.items.find(i=>i.article.id===articleID);if(item)await NewsAPI.call('openLink',{url:item.article.url});break;}
        case 'keep':{if(!edition||pendingAction)break;const current=edition, gen=generation;pendingAction=true;render();let result='';try{const kept=await NewsAPI.call<{retained:boolean}>('newspaperKeep',{id:current.id,enabled:!current.kept});if(generation===gen&&edition===current){if(kept.retained){current.kept=!current.kept;result=current.kept?'Edición conservada en este equipo.':'La edición queda entre las recientes.';}else{edition=null;articleID='';resetTranslation();view='selection';images.clear();archive=await NewsAPI.call<NewspaperSummary[]>('newspaperList');result='Esta edición antigua salió de la hemeroteca. Se mantienen las tres más recientes.';}}}finally{pendingAction=false;if(dialog().open&&gen===generation){render();if(result)message(result);}}break;}
        case 'save-article':{if(!edition||pendingAction)break;const id=articleID, editionID=edition.id, gen=generation;pendingAction=true;render();let saved=false;try{await NewsAPI.call('newspaperSave',{editionId:editionID,id});savedItems.add(id);saved=true;}finally{pendingAction=false;if(dialog().open&&gen===generation){render();if(saved)message('Artículo conservado en Guardadas.');}}break;}
      }
    } catch(e){if(dialog().open)message(e instanceof Error?e.message:'No se pudo completar la operación.');}
  }
  function init(): void {
    dialog().addEventListener('click',e=>{void click(e);});
    dialog().addEventListener('change',rememberSelection);
    dialog().addEventListener('submit',e=>{if((e.target as HTMLFormElement).id==='np-selection-form'){e.preventDefault();void create(e.target as HTMLFormElement);}});
    dialog().addEventListener('close',()=>{cancelBuild();resetTranslation();images.clear();loadingImages.clear();trigger?.focus({preventScroll:true});});
    dialog().addEventListener('keydown',e=>{if(e.key==='Escape'&&articleID){e.preventDefault();backToCover();}});
  }
  if(typeof document!=='undefined')document.addEventListener('DOMContentLoaded',init);
}
