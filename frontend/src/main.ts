namespace NewsUI {
  const collapsedCategories = new Set<string>();
  const translated = new NewsState.TranslationState<NewsView>();
  const selection = new NewsState.Selection<NewsView>();
  const refreshIntent = new NewsState.RefreshIntent();
  let bootstrap: NewsBootstrap = {follows: [], featureCategories: {}, categories: [], sources: [], statuses: [], assignments: [], revision: 0, guardianConfigured: false};
  let followId = '', mmoView = 'all';
  let rows: NewsRow[] = [], category = '', savedOnly = false, search = '', cursor = '';
  let searchTimer: ReturnType<typeof setTimeout>, refreshTimer: ReturnType<typeof setTimeout>, toastTimer: ReturnType<typeof setTimeout>;
  let sourceCategory = '', filterMode = 'all', saving = false, hasInitial = false;
  const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;
  const esc = (value: unknown) => String(value ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]!));
  const svg = (name: string) => `<svg aria-hidden="true"><use href="#i-${name}"></use></svg>`;
  const relative = (stamp: string | null): string => {
    if (!stamp) return 'Fecha no disponible';
    const date = new Date(stamp); if (!Number.isFinite(date.getTime())) return 'Fecha no disponible';
    const minutes = Math.round((Date.now() - date.getTime()) / 60000);
    if (minutes >= 0 && minutes < 1) return 'Hace un momento';
    if (minutes > 0 && minutes < 60) return `Hace ${minutes} min`;
    if (minutes >= 60 && minutes < 1440) return `Hace ${Math.floor(minutes / 60)} h`;
    return date.toLocaleDateString('es-EC', {day: 'numeric', month: 'short'});
  };
  const dateLabel = (row: {publishedAt: string | null; modifiedAt?: string|null; firstSeenAt: string; datePrecision?: string}) => {
    const d = NewsState.articleDate(row);
    return d.prefix + (d.day ? new Date(d.stamp).toLocaleDateString('es-EC', {day:'numeric',month:'short',year:'numeric',timeZone:'UTC'}) : relative(d.stamp));
  };
  const categoryName = (id: string) => bootstrap.categories.find(c => c.id === id)?.name || id;
  const statusLabel = (code: string) => ({network: 'No se pudo conectar', invalid_feed: 'La URL no entregó un feed válido', http_403: 'El sitio no permitió el acceso', http_404: 'Canal no encontrado', http_429: 'Esperando el límite del proveedor', credential_required: 'Necesita tu clave API', unverified_connector: 'Conector sin validar', too_large: 'La respuesta superó el límite', site_structure_changed: 'Cambió la estructura del sitio'}[code] || 'La última consulta falló');
  function toast(message: string): void { $('toast').textContent = message; clearTimeout(toastTimer); toastTimer = setTimeout(() => $('toast').textContent = '', 4500); }
  function error(e: unknown): void { toast(e instanceof Error ? e.message : 'No se pudo completar la operación.'); }
  function updateStatus(): void {
    const enabled = bootstrap.sources.filter(s => s.enabled);
    const active = bootstrap.statuses.filter(s => enabled.some(e => e.id === s.sourceId));
    const failures = active.filter(s => s.errorCode).length;
    const success = active.map(s => s.lastSuccessAt).filter((x): x is string => !!x).sort().at(-1);
    let label = enabled.length ? 'Buscando novedades automáticamente' : 'Sin fuentes activas';
    if (success) label = `Última consulta: ${relative(success)}`;
    if (failures) label = `${success ? label + ' · ' : ''}${NewsState.sourceFailuresLabel(bootstrap.sources,active)}`;
    $('sync-label').textContent = label;
    const syncButton=$('sync-label').closest<HTMLButtonElement>('button');
    if(syncButton)syncButton.title=active.filter(s=>s.errorCode).map(s=>`${bootstrap.sources.find(source=>source.id===s.sourceId)?.name || s.sourceId}: ${statusLabel(s.errorCode)}${s.nextAttemptAt?' · Próximo intento: '+new Date(s.nextAttemptAt).toLocaleTimeString('es-EC'):''}`).join('\n') || 'Ver estado de las fuentes';
    $('sync-indicator').classList.toggle('has-error', failures > 0);
    $('source-summary').textContent = `${enabled.length} fuentes activas · español e inglés`;
  }
  function navigationCategory(c: NewsCategory, child = false): string {
    return `<button class="nav-item ${child ? 'nav-subsection' : ''} ${category === c.id && !savedOnly ? 'active' : ''}" data-action="category" data-id="${esc(c.id)}" ${category === c.id && !savedOnly ? 'aria-current="page"' : ''}>${svg(NewsState.categoryIcon(c, bootstrap.featureCategories || {}))}<span>${esc(c.name)}</span></button>`;
  }
  function categoryBranches(): string {
    return NewsState.categoryTree(bootstrap.categories).map(branch => {
      const c = branch.category;
      if (!branch.children.length) return navigationCategory(c);
      const expanded = !collapsedCategories.has(c.id), activeChild = !savedOnly && branch.children.some(child => child.id === category);
      return `<div class="nav-branch"><div class="nav-parent ${activeChild ? 'has-active-child' : ''}">${navigationCategory(c)}<button class="icon-button section-disclosure" data-action="category-toggle" data-id="${esc(c.id)}" aria-expanded="${expanded}" aria-controls="subcategories-${esc(c.id)}" aria-label="${expanded ? 'Contraer' : 'Mostrar'} subsecciones de ${esc(c.name)}">${svg('chevron')}</button></div><div class="nav-children" id="subcategories-${esc(c.id)}" ${expanded ? '' : 'hidden'}>${branch.children.map(child => navigationCategory(child, true)).join('')}</div></div>`;
    }).join('');
  }
  function parentOptions(id = '', selected = ''): string {
    return `<option value="">Categoría principal</option>` + NewsState.categoryParents(bootstrap.categories,id).map(c => `<option value="${esc(c.id)}" ${c.id === selected ? 'selected' : ''}>${esc(NewsState.categoryLabel(bootstrap.categories,c.id))}</option>`).join('');
  }

  function renderNavigation(): void {
    const focus = NewsState.captureFocus($('navigation'), document.activeElement);
    $('navigation').innerHTML = `<button class="nav-item ${!category && !savedOnly ? 'active' : ''}" data-action="home" ${!category && !savedOnly ? 'aria-current="page"' : ''}>${svg('home')}<span>Portada</span></button><button class="nav-item ${savedOnly ? 'active' : ''}" data-action="saved" ${savedOnly ? 'aria-current="page"' : ''}>${svg('save')}<span>Guardadas</span></button><p class="nav-label">Tus temas</p>` + categoryBranches();
    $('section-title').textContent = savedOnly ? 'Guardadas' : category ? categoryName(category) : 'Tu portada';
    $('section-description').textContent = savedOnly ? 'Tus copias y enlaces para después' : category ? (bootstrap.categories.find(c => c.id === category)?.parentId ? NewsState.categoryLabel(bootstrap.categories,category) + ' · Noticias de tus fuentes' : 'Noticias de las fuentes que elegiste') : 'Ecuador, el mundo y lo que te interesa';
    updateStatus(); renderFollowFilters();
    NewsState.restoreFocus($('navigation'), focus);
  }
  async function refresh(selectFirst = false): Promise<void> {
    const generation = refreshIntent.begin(selectFirst);
    const previousCount = selectFirst ? 0 : rows.length;
    const pane = $('news-list');
    const visibleAnchor = selectFirst ? undefined : [...pane.querySelectorAll<HTMLElement>('[data-row]')].find(n => n.offsetTop + n.offsetHeight > pane.scrollTop)?.dataset.row;
    try {
      const state = await NewsAPI.call<NewsBootstrap>('bootstrap');
      if (!refreshIntent.isCurrent(generation)) return;
      bootstrap = state;
      if (category && !state.categories.some(c => c.id === category)) { category = ''; search = ''; $('search').setAttribute('value', ''); }
      renderNavigation();
      const query = {categoryId: category, savedOnly, search, ...currentFilters(), limit: 100};
      const page = await NewsAPI.call<NewsPage>('list', query);
      if (!refreshIntent.isCurrent(generation)) return;
      // Retain the loaded window, including its visible anchor, when new rows arrive.
      while (page.nextCursor && (page.items.length < previousCount || (visibleAnchor && !page.items.some(r => r.id === visibleAnchor)))) {
        const next = await NewsAPI.call<NewsPage>('list', {...query, cursor: page.nextCursor});
        if (!refreshIntent.isCurrent(generation)) return;
        page.items.push(...next.items); page.nextCursor = next.nextCursor;
      }
      rows = page.items; cursor = page.nextCursor; hasInitial = true; renderList();
      if (refreshIntent.consumeSelection(generation)) {
        if (rows.length) await openArticle(rows[0].id);
        else { selection.invalidate(); renderEmptyReader(); }
      }
    } catch (e) { if (!refreshIntent.isCurrent(generation)) return; error(e); if (!hasInitial) $('news-items').innerHTML = `<div class="empty"><h3>No se pudo abrir el noticiero</h3><p>${esc(e instanceof Error ? e.message : e)}</p></div>`; }
  }
  function renderList(): void {
    const pane = $('news-list'); const oldScroll = pane.scrollTop;
    const focus = NewsState.captureFocus(pane, document.activeElement);
    const previousNodes = [...pane.querySelectorAll<HTMLElement>('[data-row]')];
    const anchor = previousNodes.find(n => n.offsetTop + n.offsetHeight > oldScroll);
    const anchorID = anchor?.dataset.row, anchorTop = anchor?.offsetTop || 0;
    let group = '';
    $('news-items').innerHTML = rows.map(row => {
      const nextGroup = savedOnly ? 'Guardadas' : category ? categoryName(category) : row.categoryNames?.[0] || categoryName(row.categoryIds?.[0] || '');
      const heading = group !== nextGroup ? `<div class="list-group">${esc(nextGroup)}</div>` : ''; group = nextGroup;
      return `${heading}<article class="news-row ${selection.id === row.id ? 'selected' : ''}" data-row="${esc(row.id)}"><button class="news-open" data-action="article" data-id="${esc(row.id)}" ${selection.id === row.id ? 'aria-current="true"' : ''}><span class="news-source">${esc(row.sourceName)}</span><h3>${esc(row.title)}</h3>${row.followNames?.length ? `<span class="follow-names">${esc(row.followNames.join(' · '))}</span>` : ''}<span class="news-meta"><span>${esc(dateLabel(row))}</span><span>${row.contentKind === 'body' ? 'Texto disponible' : 'Extracto o enlace'}</span></span></button><button class="icon-button bookmark ${row.saved ? 'is-saved' : ''}" data-action="bookmark" data-id="${esc(row.id)}" aria-label="${row.saved ? 'Quitar de guardadas' : 'Guardar noticia'}: ${esc(row.title)}" aria-pressed="${row.saved}">${svg('save')}</button></article>`;
    }).join('');
    if (!rows.length) {
      const assigned = bootstrap.assignments.filter(a => !category || a.categoryId === category);
      const enabled = bootstrap.sources.filter(s => s.enabled && assigned.some(a => a.sourceId === s.id));
      const title = savedOnly ? 'Tu próxima lectura empieza aquí' : search ? 'No hay coincidencias' : !enabled.length ? 'Esta sección necesita fuentes' : 'Todavía no hay noticias disponibles';
      const text = savedOnly ? 'Guarda una noticia desde cualquier sección. El texto disponible se conservará junto a su enlace.' : search ? 'Prueba otras palabras en esta sección.' : !enabled.length ? 'Agrega o activa fuentes desde Personalizar.' : 'Las fuentes se consultan automáticamente. Puedes revisar su estado y los filtros en Personalizar.';
      $('news-items').innerHTML = `<div class="empty" tabindex="-1"><h3>${title}</h3><p>${text}</p>${!savedOnly && !search ? '<button class="secondary" data-action="settings">Ver fuentes</button>' : ''}</div>`;
    }
    if (!rows.length && followEmpty()) $('news-items').innerHTML = followEmpty();
    $('more').hidden = !cursor;
    const newAnchor = [...pane.querySelectorAll<HTMLElement>('[data-row]')].find(n => n.dataset.row === anchorID);
    pane.scrollTop = newAnchor ? NewsState.scrollAfterInsert(oldScroll, anchorTop, newAnchor.offsetTop) : oldScroll;
    if (focus && !NewsState.restoreFocus(pane, focus)) {
      const oldIndex = previousNodes.findIndex(n => n.dataset.row === focus.item);
      const next = rows[Math.max(0, Math.min(oldIndex, rows.length - 1))];
      const control = [...pane.querySelectorAll<HTMLElement>('[data-action="article"]')].find(n => n.dataset.id === next?.id);
      (control || pane.querySelector<HTMLElement>('.empty'))?.focus({preventScroll: true});
    }
  }
  function renderEmptyReader(): void { translated.reset(); $('reader-content').innerHTML = `<div class="reader-empty">${svg('news')}<h2>Un lugar para leer con calma</h2><p>Selecciona una noticia de la lista. Aquí aparecerá el texto disponible o el enlace al original.</p></div>`; $('reader-actions').innerHTML = ''; }
  async function openArticle(id: string): Promise<void> {
    translated.reset();
    refreshIntent.cancelSelection();
    const token = selection.begin(id); renderList(); $('workspace').classList.add('reading');
    $('reader-content').innerHTML = '<div class="empty" role="status">Abriendo noticia…</div>'; $('reader-actions').innerHTML = '';
    try { const view = await NewsAPI.call<NewsView>('article', {id, fromSaved: savedOnly}); if (!selection.apply(token, view)) return; renderReader(view); $('reader').scrollTop = 0; }
    catch (e) { if (selection.isCurrent(token)) { $('reader-content').innerHTML = `<div class="empty"><h3>No se pudo abrir la noticia</h3><p>${esc(e instanceof Error ? e.message : e)}</p></div>`; } }
  }
  function renderReader(view: NewsView): void {
    if (translated.showing && translated.value) view = translated.value;
    const focus = NewsState.captureFocus($('reader'), document.activeElement);
    const a = view.article, row = rows.find(r => r.id === a.id); const isSaved = savedOnly || !!row?.saved;
    $('reader-actions').innerHTML = `<button class="secondary ${isSaved ? 'pressed' : ''}" data-action="bookmark" data-id="${esc(a.id)}" aria-pressed="${isSaved}">${svg(isSaved ? 'check' : 'save')}${isSaved ? 'Guardada' : 'Guardar'}</button><button class="secondary" data-action="original" data-id="${esc(a.id)}">${svg('out')}Abrir original</button><button class="secondary" data-action="translate" ${translated.pending ? 'disabled aria-busy="true"' : ''}>${svg(translated.showing ? 'back' : 'globe')}${translated.pending ? 'Traduciendo…' : translated.showing ? 'Ver original' : 'Traducir al español'}</button>`;
    $('reader-content').innerHTML = `<article class="reader-article"><div class="article-category">${esc(savedOnly ? 'Guardada' : category ? NewsState.categoryLabel(bootstrap.categories,category) : row?.categoryNames?.[0] || 'Noticias')}</div><h1>${esc(a.title)}</h1><div class="article-byline">${esc(view.sourceName)}<br><time title="${esc(a.publishedAt || a.firstSeenAt)}">${esc(dateLabel(a))}</time>${a.language ? ` · ${esc(a.language)}` : ''}</div>${translated.showing ? '<p class="translation-label">Traducción al español · Google Cloud Translation</p>' : ''}${a.bodyHtml ? `<div class="article-body">${a.bodyHtml}</div>` : `<div class="external-reading"><h2>Continúa en el sitio original</h2>${a.excerpt ? `<p>${esc(a.excerpt)}</p>` : ''}<p>Esta noticia no tiene una copia del artículo disponible. Puedes guardar el enlace y abrirlo en tu navegador.</p><button class="primary" data-action="original" data-id="${esc(a.id)}">${svg('out')}Abrir sitio original</button></div>`}<p class="article-notice">${esc(view.notice)}</p></article>`;
    NewsState.restoreFocus($('reader'), focus);
  }
  const translationTarget = () => `${savedOnly ? 'saved' : 'live'}:${selection.id}`;
  async function translateCurrent(): Promise<void> {
    const original = selection.current; if (!original || translated.pending) return;
    if (translated.showing) { translated.showing = false; renderReader(original); return; }
    if (translated.value) { translated.showing = true; renderReader(original); return; }
    const id = selection.id, fromSaved = savedOnly, target = translationTarget(), token = translated.begin(target);
    renderReader(original);
    try {
      const result = await NewsAPI.call<NewsTranslation>('translate', {id, fromSaved, contentHash: original.contentHash || ''});
      if (selection.current !== original || !translated.apply(token, translationTarget(), result.view)) return;
      renderReader(original);
    } catch (e) {
      if (translated.fail(token, translationTarget()) && selection.current === original) { error(e); renderReader(original); }
    }
  }

  async function toggleSaved(id: string): Promise<void> {
    if (saving) return; saving = true;
    const isSaved = rows.find(r => r.id === id)?.saved || savedOnly;
    const index = rows.findIndex(r => r.id === id), nextID = (rows[index + 1] || rows[index - 1])?.id;
    const wasSelected = selection.id === id;
    try {
      await NewsAPI.call(isSaved ? 'unsave' : 'save', {id}); rows.forEach(r => { if (r.id === id) r.saved = !isSaved; }); renderList();
      if (selection.current?.article.id === id) renderReader(selection.current);
      toast(isSaved ? 'Noticia quitada de guardadas' : 'Noticia guardada');
      if (savedOnly && isSaved) {
        await refresh(false);
        const next = rows.find(r => r.id === nextID) || rows[0];
        if (wasSelected) { selection.invalidate(); if (next) await openArticle(next.id); else renderEmptyReader(); }
        const control = [...$('news-list').querySelectorAll<HTMLElement>('[data-action="article"]')].find(n => n.dataset.id === next?.id);
        (control || $('news-list').querySelector<HTMLElement>('.empty'))?.focus({preventScroll: true});
      }
    }
    catch (e) { error(e); } finally { saving = false; }
  }
  async function navigate(id: string, saved: boolean): Promise<void> { category = id; savedOnly = saved; NewsState.expandCategory(bootstrap.categories, id, collapsedCategories); followId = ''; mmoView = 'all'; search = ''; ($('search') as HTMLInputElement).value = ''; selection.invalidate(); renderEmptyReader(); rows = []; cursor = ''; renderList(); $('workspace').classList.remove('reading'); $('news-list').scrollTop = 0; await refresh(true); }
  async function loadMore(): Promise<void> {
    if (!cursor) return; const generation = refreshIntent.version, expected = cursor;
    try { const page = await NewsAPI.call<NewsPage>('list', {categoryId: category, savedOnly, search, ...currentFilters(), cursor, limit: 100}); if (!refreshIntent.isCurrent(generation) || expected !== cursor) return; const known = new Set(rows.map(r => r.id)); rows.push(...page.items.filter(r => !known.has(r.id))); cursor = page.nextCursor; renderList(); } catch (e) { error(e); }
  }
  function settingsTab(tab: string): void {
    document.querySelectorAll<HTMLElement>('[data-settings-panel]').forEach(p => p.hidden = p.dataset.settingsPanel !== tab);
    document.querySelectorAll<HTMLElement>('[data-action="settings-tab"]').forEach(b => { b.classList.toggle('active', b.dataset.tab === tab); b.setAttribute('aria-selected', String(b.dataset.tab === tab)); });
  }
  function renderSettings(): void {
    const focus = NewsState.captureFocus($('settings'), document.activeElement);
    $('topic-editor').innerHTML = NewsState.categoryTree(bootstrap.categories).flatMap(b => [b.category,...b.children]).map(c => `<form class="topic-edit" data-form="rename-category" data-id="${esc(c.id)}"><label class="sr-only" for="category-${esc(c.id)}">Nombre de categoría</label><input id="category-${esc(c.id)}" name="name" value="${esc(c.name)}" required maxlength="100"><label class="sr-only" for="parent-${esc(c.id)}">Sección principal de ${esc(c.name)}</label><select id="parent-${esc(c.id)}" name="parentId" aria-label="Sección principal de ${esc(c.name)}" ${bootstrap.categories.some(child => child.parentId === c.id) ? 'disabled title="Esta categoría ya tiene subsecciones"' : ''}>${parentOptions(c.id,c.parentId || '')}</select><button class="secondary" type="submit">Guardar</button><button class="danger-text" type="button" data-action="delete-category" data-id="${esc(c.id)}">Quitar</button></form>`).join('') || '<p>No tienes categorías. Crea la primera para empezar.</p>';
    const selectedParent = ($('new-category-parent') as HTMLSelectElement).value;
    $('new-category-parent').innerHTML = parentOptions('',selectedParent);
    if (!bootstrap.categories.some(c => c.id === sourceCategory)) sourceCategory = bootstrap.categories[0]?.id || '';
    $('source-category').innerHTML = bootstrap.categories.map(c => `<option value="${esc(c.id)}" ${c.id === sourceCategory ? 'selected' : ''}>${esc(NewsState.categoryLabel(bootstrap.categories,c.id))}</option>`).join('');
    $('feed-category').innerHTML = bootstrap.categories.map(c => `<option value="${esc(c.id)}">${esc(NewsState.categoryLabel(bootstrap.categories,c.id))}</option>`).join('');
    const usage = bootstrap.translationUsage;
    $('translation-state').textContent = bootstrap.translationConfigured ? `Clave configurada (${bootstrap.translationKeySource || 'configuración privada'}). Solo se envía texto a Google al pulsar Traducir.` : 'Configura tu clave de Cloud Translation o agrega key=… a tu archivo .env.';
    $('translation-usage').textContent = usage ? `Uso local ${usage.month}: ${usage.used.toLocaleString('es-EC')} / ${usage.limit.toLocaleString('es-EC')} caracteres reservados. Incluye intentos fallidos; otros clientes del proyecto no están incluidos.` : '';
    const fileKey = bootstrap.translationConfigured && bootstrap.translationKeySource !== 'configuración privada';
    $('translation-key-form').hidden = !!fileKey;
    $('translation-file-help').hidden = !fileKey;
    $('guardian-state').textContent = bootstrap.guardianConfigured ? 'Tu clave está configurada. No se muestra ni se devuelve a la interfaz.' : 'Opcional. La aplicación funciona con sus feeds sin esta clave.';
    renderSources(); renderFollows();
    if (focus && !NewsState.restoreFocus($('settings'), focus)) $('new-category').focus();
  }
  function renderSources(): void {
    const focus = NewsState.captureFocus($('source-editor'), document.activeElement);
    const expanded = new Set([...$('source-editor').querySelectorAll<HTMLDetailsElement>('details[open]')].map(el => el.closest<HTMLFormElement>('form')?.dataset.id));
    $('source-editor').innerHTML = bootstrap.sources.filter(s => filterMode !== 'enabled' || s.enabled).map(source => {
      const assignment = bootstrap.assignments.find(a => a.sourceId === source.id && a.categoryId === sourceCategory), status = bootstrap.statuses.find(s => s.sourceId === source.id);
      const statusText = status?.errorCode ? statusLabel(status.errorCode) : status?.lastSuccessAt ? `Consultada ${relative(status.lastSuccessAt)}${status.latestPublishedAt ? ' · última publicación: ' + relative(status.latestPublishedAt) : status.latestUpdatedAt ? ' · última actualización: ' + relative(status.latestUpdatedAt) : ''}` : 'Pendiente de primera comprobación';
      return `<section class="source-card"><div class="source-head"><label><input type="checkbox" data-action="source-toggle" data-id="${esc(source.id)}" ${source.enabled ? 'checked' : ''}><strong>${esc(source.name)}</strong></label><button class="text-button" data-action="source-link" data-url="${esc(source.url)}">Visitar</button></div><p class="source-state ${status?.errorCode ? 'source-error' : ''}">${esc(statusText)}</p>${source.note ? `<p class="source-note">${esc(source.note)}</p>` : ''}<label class="assignment"><input type="checkbox" data-action="assignment-toggle" data-id="${esc(source.id)}" ${assignment ? 'checked' : ''} ${!sourceCategory ? 'disabled' : ''}>Incluir en ${esc(NewsState.categoryLabel(bootstrap.categories,sourceCategory))}</label>${assignment ? sourceRules(source.id, assignment.rule, expanded.has(source.id)) : ''}</section>`;
    }).join('');
    if (focus && !NewsState.restoreFocus($('source-editor'), focus)) $('source-category').focus();
  }
  function currentFilters(): {followId: string; mmoView: string} { return NewsState.followFilters(category, savedOnly, bootstrap.featureCategories || {}, bootstrap.follows || [], followId, mmoView); }
  function renderFollowFilters(): void {
    const f = currentFilters(); followId = f.followId;
    const scope = !savedOnly && category ? Object.keys(bootstrap.featureCategories || {}).find(k => bootstrap.featureCategories[k] === category) : '';
    const root = $('follow-filters'), focus = NewsState.captureFocus(root, document.activeElement);
    root.hidden = !scope;
    if (!scope) { root.innerHTML = ''; return; }
    const follows = (bootstrap.follows || []).filter(p => p.enabled && p.scope === scope);
    root.innerHTML = `${scope === 'mmos' ? `<label>Ver<select id="mmo-view"><option value="all" ${mmoView === 'all' ? 'selected' : ''}>Todo</option><option value="discover" ${mmoView === 'discover' ? 'selected' : ''}>Descubrir MMOs</option><option value="followed" ${mmoView === 'followed' ? 'selected' : ''}>Proyectos seguidos</option></select></label>` : ''}<label>Seguimiento<select id="follow-filter" ${mmoView === 'discover' && scope === 'mmos' ? 'disabled' : ''}><option value="">Todos</option>${follows.map(p => `<option value="${esc(p.id)}" ${p.id === followId ? 'selected' : ''}>${esc(p.name)}</option>`).join('')}</select></label><button class="text-button" data-action="manage-follows">Gestionar seguimientos</button>`;
    const profile = follows.find(p => p.id === followId);
    if (profile?.coverage) root.innerHTML += `<p class="coverage-note">${esc(profile.coverage)}</p>`;
    NewsState.restoreFocus(root, focus);
  }
  function followEmpty(): string {
    const f = (bootstrap.follows || []).find(p => p.id === followId); if (!f || search || savedOnly) return '';
    const ids = new Set(f.matchers.map(m => m.sourceId));
    const enabled = bootstrap.sources.filter(s => ids.has(s.id) && s.enabled);
    const states = bootstrap.statuses.filter(s => enabled.some(e => e.id === s.sourceId));
    const errors = states.filter(s => s.errorCode);
    const dates = states.flatMap(s => [s.latestPublishedAt, s.latestUpdatedAt]).filter((v): v is string => !!v).sort();
    const latest = dates.at(-1);
    const text = !ids.size ? 'Este seguimiento necesita una fuente y sus reglas.' : !enabled.length ? 'Sus fuentes están desactivadas o ya no existen.' : errors.length ? `${errors.length} fuente(s) tienen errores. Puedes revisar su estado en Personalizar.` : !states.some(s => s.lastSuccessAt) ? 'Esperando la primera consulta automática de sus fuentes.' : 'No hay noticias que coincidan en los últimos 30 días. Las fuentes se seguirán consultando automáticamente.';
    return `<div class="empty"><h3>Sin novedades de ${esc(f.name)}</h3><p>${esc(text)}</p>${latest ? `<p>Última fecha informada por sus fuentes: ${esc(new Date(latest).toLocaleDateString('es-EC'))}.</p>` : ''}${f.coverage ? `<p>${esc(f.coverage)}</p>` : ''}${f.officialUrl ? `<button class="secondary" data-action="source-link" data-url="${esc(f.officialUrl)}">Visitar sitio oficial</button>` : ''}<button class="text-button" data-action="manage-follows">Revisar seguimiento</button></div>`;
  }
  function renderFollows(): void {
    const root = $('follow-list'), focus = NewsState.captureFocus(root, document.activeElement);
    root.innerHTML = (bootstrap.follows || []).map(f => `<section class="source-card"><div class="source-head"><label><input type="checkbox" data-action="follow-toggle" data-id="${esc(f.id)}" ${f.enabled ? 'checked' : ''}><strong>${esc(f.name)}</strong></label><button class="secondary" data-action="edit-follow" data-id="${esc(f.id)}">Editar</button><button class="danger-text" data-action="delete-follow" data-id="${esc(f.id)}">Quitar</button></div><p class="help">${f.scope === 'games' ? 'Juegos' : 'MMOs'} · ${esc(f.platforms?.join(', '))} · ${f.matchers.length} reglas de fuente</p>${f.coverage ? `<p class="source-note">${esc(f.coverage)}</p>` : ''}</section>`).join('') || '<p>No tienes seguimientos. Agrega un juego o un proyecto MMO.</p>';
    NewsState.restoreFocus(root, focus);
  }
  function matcherFields(m: {sourceId: string; rule: NewsRule}, index: number): string {
    const fields: [keyof NewsRule,string][] = [['terms','Incluir palabras'],['excludeTerms','Excluir palabras'],['topics','Incluir etiquetas completas'],['excludeTopics','Excluir etiquetas completas'],['paths','Incluir secciones URL'],['excludePaths','Excluir secciones URL']];
    return `<fieldset class="follow-matcher"><legend>Fuente ${index+1}</legend><label>Fuente<select name="source${index}"><option value="">Sin fuente (omitir regla)</option>${bootstrap.sources.map(s => `<option value="${esc(s.id)}" ${s.id === m.sourceId ? 'selected' : ''}>${esc(s.name)}${s.enabled ? '' : ' (desactivada)'}</option>`).join('')}</select></label><div class="rule-fields">${fields.map(([key,label]) => `<label>${label}<input name="${index}-${key}" value="${esc(m.rule[key]?.join(', ') || '')}" placeholder="Valores separados por comas"></label>`).join('')}</div></fieldset>`;
  }
  function editFollow(id = ''): void {
    const f = (bootstrap.follows || []).find(p => p.id === id) || {id:'', name:'',scope:'games',enabled:true,platforms:['PC'],officialUrl:'',coverage:'',matchers:[]};
    const ms = f.matchers.length ? f.matchers : [{sourceId:'',rule:{}}];
    $('follow-editor').innerHTML = `<form class="follow-form" data-form="follow" data-id="${esc(f.id)}" data-count="${ms.length}"><h3>${id ? 'Editar seguimiento' : 'Nuevo seguimiento'}</h3><label>Nombre<input id="follow-name" name="name" value="${esc(f.name)}" maxlength="100" required></label><div class="rule-fields"><label>Sección<select name="scope"><option value="games" ${f.scope === 'games' ? 'selected' : ''}>Juegos</option><option value="mmos" ${f.scope === 'mmos' ? 'selected' : ''}>MMOs</option></select></label><label>Plataformas<input name="platforms" value="${esc(f.platforms?.join(', '))}" placeholder="PC, Android"></label></div><label>Sitio oficial<input type="url" name="officialUrl" value="${esc(f.officialUrl)}"></label><label>Nota de cobertura<input name="coverage" value="${esc(f.coverage || '')}"></label><label class="assignment"><input type="checkbox" name="enabled" ${f.enabled ? 'checked' : ''}>Seguimiento activo</label><p class="help">Los filtros personalizados en Fuentes pueden restringir esta selección. Cada fuente tiene sus propias reglas. Coincidir con una basta; las exclusiones prevalecen dentro de cada regla. Vacío incluye toda esa fuente. Para quitar una regla selecciona «Sin fuente».</p><div id="follow-matchers">${ms.map(matcherFields).join('')}</div><button class="text-button" type="button" data-action="add-matcher">Agregar otra fuente</button><div class="form-actions"><button class="primary" type="submit">Guardar seguimiento</button><button class="secondary" type="button" data-action="cancel-follow">Cancelar</button></div></form>`;
    $('follow-name').focus();
  }
  async function filterChanged(): Promise<void> {
    refreshIntent.invalidate(); selection.invalidate(); rows = []; cursor = ''; renderEmptyReader(); renderList(); $('news-list').scrollTop = 0; await refresh(true);
  }

  function sourceRules(id: string, rule: NewsRule, expanded = false): string {
    const field = (name: keyof NewsRule, label: string, placeholder: string): string => `<label>${label}<input name="${name}" value="${esc(rule[name]?.join(', ') || '')}" placeholder="${placeholder}"></label>`;
    return `<form class="source-rules" data-form="rules" data-id="${esc(id)}"><div class="rule-fields">${field('terms', 'Incluir palabras', 'Ej.: anime, manga')}${field('excludeTerms', 'Excluir palabras', 'Ej.: quiz, lotería')}</div><details ${expanded ? 'open' : ''}><summary>Etiquetas del medio y secciones</summary><div class="rule-fields">${field('topics', 'Incluir etiquetas', 'Ej.: Anime, Manga')}${field('excludeTopics', 'Excluir etiquetas', 'Ej.: Games')}${field('paths', 'Incluir secciones de URL', 'Ej.: /actualidad/ecuador/')}${field('excludePaths', 'Excluir secciones de URL', 'Ej.: /opinion/')}</div></details><p class="rules-help">Se incluye si coincide con alguna palabra, etiqueta o sección. Las exclusiones prevalecen. Todo vacío incluye todas las noticias. Separa valores con comas; las etiquetas coinciden por nombre completo.</p><button class="secondary" type="submit">Aplicar selección</button></form>`;
  }
  async function openSettings(): Promise<void> { try { bootstrap = await NewsAPI.call<NewsBootstrap>('bootstrap'); renderSettings(); settingsTab('topics'); ($('settings') as HTMLDialogElement).showModal(); } catch (e) { error(e); } }
  async function preferencesChanged(): Promise<void> { bootstrap = await NewsAPI.call<NewsBootstrap>('bootstrap'); renderSettings(); renderNavigation(); await refresh(false); }
  async function submit(form: HTMLFormElement): Promise<void> {
    const values = new FormData(form); const button = form.querySelector<HTMLButtonElement>('button[type="submit"]'); if (button) button.disabled = true;
    try {
      switch (form.dataset.form) {
        case 'follow': await NewsAPI.call('putFollow', NewsState.followValues(values, form.dataset.id || '', Number(form.dataset.count))); $('follow-editor').innerHTML = ''; await preferencesChanged(); toast('Seguimiento guardado'); break;
        case 'add-category': await NewsAPI.call('putCategory', {name: values.get('name'), parentId: values.get('parentId') || ''}); form.reset(); await preferencesChanged(); break;
        case 'rename-category': { const old = bootstrap.categories.find(c => c.id === form.dataset.id)!; await NewsAPI.call('putCategory', {...old, name: values.get('name'), parentId: values.get('parentId') ?? old.parentId ?? ''}); await preferencesChanged(); break; }
        case 'rules': await NewsAPI.call('setAssignment', {sourceId: form.dataset.id, categoryId: sourceCategory, rule: NewsState.selectionRule(values)}); await preferencesChanged(); toast('Filtro aplicado a las noticias disponibles'); break;
        case 'add-feed': {
          const url = String(values.get('url') || ''), categoryId = String(values.get('categoryId') || '');
          if (!categoryId) throw new Error('Crea una categoría antes de agregar una fuente.');
          $('feed-message').textContent = 'Buscando un canal disponible…';
          const choices = await NewsAPI.call<FeedChoice[]>('discover', {url});
          if (!choices.length) throw new Error('No encontramos un feed compatible. Puedes agregar la URL RSS/Atom directamente o elegir otra fuente.');
          if (choices.length === 1) { await NewsAPI.call('addFeed', {url: choices[0].url, categoryId}); $('feed-message').textContent = 'Fuente agregada. Las noticias se buscarán automáticamente.'; form.reset(); await preferencesChanged(); }
          else { $('feed-choices').innerHTML = '<p>Elige el canal que quieres agregar:</p>' + choices.map(c => `<button class="feed-choice secondary" type="button" data-action="choose-feed" data-url="${esc(c.url)}" data-category="${esc(categoryId)}">${esc(c.title || c.url)}</button>`).join(''); $('feed-message').textContent = ''; }
          break;
        }
        case 'translation-key': await NewsAPI.call('setCredential', {ref:'google-translate',value:values.get('key')}); form.reset(); await preferencesChanged(); toast('Clave de traducción guardada'); break;
        case 'guardian': await NewsAPI.call('setCredential', {ref: 'guardian', value: values.get('key')}); await NewsAPI.call('setSourceEnabled', {id: 'guardian-api', enabled: true}); form.reset(); await preferencesChanged(); toast('Clave guardada y fuente activada'); break;
      }
    } catch (e) { error(e); if (form.dataset.form === 'add-feed') $('feed-message').textContent = e instanceof Error ? e.message : String(e); }
    finally { if (button) button.disabled = false; }
  }
  async function clicked(event: MouseEvent): Promise<void> {
    const anchor = (event.target as Element).closest<HTMLAnchorElement>('.article-body a');
    if (anchor) { event.preventDefault(); try { await NewsAPI.call('openLink', {url: anchor.href}); } catch (e) { error(e); } return; }
    const button = (event.target as Element).closest<HTMLElement>('[data-action]'); if (!button) return;
    try {
      switch (button.dataset.action) {
        case 'newspaper': await NewspaperUI.open(bootstrap,category); break;
        case 'manage-follows': await openSettings(); settingsTab('follows'); break;
        case 'new-follow': editFollow(); break;
        case 'edit-follow': editFollow(button.dataset.id); break;
        case 'cancel-follow': $('follow-editor').innerHTML = ''; break;
        case 'add-matcher': { const form = button.closest<HTMLFormElement>('form')!; const count = Number(form.dataset.count); if (count >= 50) throw new Error('Máximo 50 reglas de fuente.'); $('follow-matchers').insertAdjacentHTML('beforeend', matcherFields({sourceId:'',rule:{}},count)); form.dataset.count = String(count+1); break; }
        case 'delete-follow': if (confirm('¿Quitar este seguimiento? Tus noticias guardadas se conservarán.')) { await NewsAPI.call('deleteFollow',{id:button.dataset.id}); $('follow-editor').innerHTML = ''; await preferencesChanged(); } break;
        case 'home': await navigate('', false); break;
        case 'saved': await navigate('', true); break;
        case 'category-toggle': { const id = button.dataset.id!; if (collapsedCategories.has(id)) collapsedCategories.delete(id); else collapsedCategories.add(id); renderNavigation(); break; }
        case 'category': await navigate(button.dataset.id || '', false); break;
        case 'article': await openArticle(button.dataset.id!); break;
        case 'bookmark': await toggleSaved(button.dataset.id!); break;
        case 'translate': await translateCurrent(); break;
        case 'original': await NewsAPI.call('open', {id: button.dataset.id, fromSaved: savedOnly}); break;
        case 'settings': await openSettings(); break;
        case 'close-settings': ($('settings') as HTMLDialogElement).close(); break;
        case 'settings-tab': settingsTab(button.dataset.tab!); break;
        case 'source-link': await NewsAPI.call('openLink', {url: button.dataset.url}); break;
        case 'more': await loadMore(); break;
        case 'back-list': $('workspace').classList.remove('reading'); break;
        case 'theme': applyTheme(!document.documentElement.classList.contains('dark')); break;
        case 'delete-category': if (confirm(`¿Quitar «${categoryName(button.dataset.id!)}»? ${bootstrap.categories.some(c => c.parentId === button.dataset.id) ? 'Sus subsecciones pasarán al nivel principal. ' : ''}Tus noticias guardadas se conservarán.`)) { await NewsAPI.call('deleteCategory', {id: button.dataset.id}); await preferencesChanged(); } break;
        case 'delete-translation-key': await NewsAPI.call('deleteCredential',{ref:'google-translate'}); await preferencesChanged(); break;
        case 'delete-key': await NewsAPI.call('deleteCredential', {ref: 'guardian'}); await NewsAPI.call('setSourceEnabled', {id: 'guardian-api', enabled: false}); await preferencesChanged(); break;
        case 'choose-feed': button.setAttribute('disabled',''); await NewsAPI.call('addFeed', {url: button.dataset.url, categoryId: button.dataset.category}); $('feed-choices').innerHTML = ''; $('feed-message').textContent = 'Fuente agregada.'; await preferencesChanged(); break;
      }
    } catch (e) { error(e); }
  }
  async function changed(event: Event): Promise<void> {
    const input = event.target as HTMLInputElement;
    try {
      if (input.id === 'follow-filter') { followId = input.value; await filterChanged(); }
      if (input.id === 'mmo-view') { mmoView = input.value; if (mmoView === 'discover') followId = ''; await filterChanged(); }
      if (input.dataset.action === 'follow-toggle') { await NewsAPI.call('setFollowEnabled',{id:input.dataset.id,enabled:input.checked}); await preferencesChanged(); }
      if (input.id === 'source-category') { sourceCategory = input.value; renderSources(); }
      if (input.id === 'source-filter') { filterMode = input.value; renderSources(); }
      if (input.dataset.action === 'source-toggle') { await NewsAPI.call('setSourceEnabled', {id: input.dataset.id, enabled: input.checked}); await preferencesChanged(); }
      if (input.dataset.action === 'assignment-toggle') { await NewsAPI.call(input.checked ? 'setAssignment' : 'removeAssignment', {sourceId: input.dataset.id, categoryId: sourceCategory, rule: {terms: []}}); await preferencesChanged(); }
    } catch (e) { error(e); await preferencesChanged(); }
  }
  function applyTheme(dark: boolean): void {
    document.documentElement.classList.toggle('dark', dark);
    const button = document.querySelector<HTMLButtonElement>('[data-action="theme"]');
    if (button) { button.setAttribute('aria-pressed', String(dark)); button.title = dark ? 'Activar modo claro' : 'Activar modo oscuro'; button.innerHTML = svg(dark ? 'sun' : 'moon'); }
  }
  async function init(): Promise<void> {
    applyTheme(false);
    renderEmptyReader();
    document.addEventListener('click', event => { void clicked(event); });
    document.addEventListener('change', event => { void changed(event); });
    document.addEventListener('submit', event => { const form = event.target as HTMLFormElement; if (!form.dataset.form) return; event.preventDefault(); void submit(form); });
    $('search').addEventListener('input', event => { search = (event.target as HTMLInputElement).value; refreshIntent.invalidate(); clearTimeout(searchTimer); searchTimer = setTimeout(() => { void refresh(false); }, 200); });
    document.addEventListener('keydown', event => { if (($('newspaper') as HTMLDialogElement).open) return; const typing = /INPUT|TEXTAREA|SELECT/.test((event.target as Element).tagName); if (event.key === '/' && !typing && !($('settings') as HTMLDialogElement).open) { event.preventDefault(); $('search').focus(); } if (event.key === 'Escape' && !($('settings') as HTMLDialogElement).open) $('workspace').classList.remove('reading'); });
    window.__nativeEvent = () => { clearTimeout(refreshTimer); refreshTimer = setTimeout(() => { void refresh(false); }, 100); };
    await refresh(true);
  }
  if (typeof document !== 'undefined') document.addEventListener('DOMContentLoaded', () => { void init(); });
}
