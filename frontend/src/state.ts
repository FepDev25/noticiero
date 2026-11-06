namespace NewsState {
  export function sourceFailuresLabel(sources: Pick<NewsSource,'id'|'name'|'enabled'>[], statuses: Pick<NewsStatus,'sourceId'|'errorCode'>[]): string {
    const failures=statuses.filter(s=>s.errorCode&&sources.some(source=>source.id===s.sourceId&&source.enabled));
    if(!failures.length)return '';
    if(failures.length>1)return `${failures.length} fuentes con error`;
    const failure=failures[0],source=sources.find(s=>s.id===failure.sourceId)!;
    return `${source.name}: ${failure.errorCode==='http_429'?'límite temporal (429)':'no se pudo consultar'}`;
  }
  export class TranslationState<T> {
    private generation = 0;
    private target = '';
    value: T | null = null;
    showing = false;
    pending = false;
    reset(): void { ++this.generation; this.target = ''; this.value = null; this.showing = false; this.pending = false; }
    begin(target: string): number { this.reset(); this.target = target; this.pending = true; return this.generation; }
    isCurrent(token: number, target: string): boolean { return token === this.generation && target === this.target; }
    apply(token: number, target: string, value: T): boolean { if (!this.isCurrent(token,target)) return false; this.value = value; this.pending = false; this.showing = true; return true; }
    fail(token: number, target: string): boolean { if (!this.isCurrent(token,target)) return false; this.pending = false; return true; }
  }

  export function categoryIcon(c: NewsCategory, roles: Record<string,string>): string {
    if (c.id === roles.games) return 'gamepad';
    if (c.id === roles.mmos) return 'mmos';
    const known: Record<string,string> = {ecuador:'ecuador',mundo:'globe',ia:'brain',deportes:'sports','anime-manga':'anime'};
    if (known[c.id]) return known[c.id];
    const named: Record<string,string> = {'chelsea fc':'football','denver nuggets':'basketball','novak djokovic':'tennis'};
    return named[c.name.toLocaleLowerCase('es').trim()] || 'topic';
  }

  export function categoryTree(categories: NewsCategory[]): {category: NewsCategory; children: NewsCategory[]}[] {
    const sorted = [...categories].sort((a,b) => a.rank-b.rank || a.id.localeCompare(b.id));
    return sorted.filter(c => !c.parentId || !categories.some(p => p.id === c.parentId)).map(category => ({category, children: sorted.filter(c => c.parentId === category.id)}));
  }
  export function categoryLabel(categories: NewsCategory[], id: string): string {
    const c = categories.find(c => c.id === id), parent = categories.find(p => p.id === c?.parentId);
    return c ? (parent ? parent.name + ' / ' : '') + c.name : id;
  }
  export function categoryParents(categories: NewsCategory[], id: string): NewsCategory[] { return categoryTree(categories).map(b => b.category).filter(c => c.id !== id); }
  export function expandCategory(categories: NewsCategory[], id: string, collapsed: Set<string>): void {
    const parent = categories.find(c => c.id === id)?.parentId; if (parent) collapsed.delete(parent);
  }

  export function followFilters(category: string, saved: boolean, roles: Record<string,string>, follows: NewsFollow[], id: string, view: string): {followId: string; mmoView: string} {
    const scope = !saved && category ? Object.keys(roles).find(k => roles[k] === category) : '';
    return {followId: scope && !(scope === 'mmos' && view === 'discover') && follows.some(f => f.id === id && f.enabled && f.scope === scope) ? id : '', mmoView: scope === 'mmos' ? (['discover','followed'].includes(view) ? view : '') : ''};
  }
  export function articleDate(a: {publishedAt: string|null; modifiedAt?: string|null; firstSeenAt: string; datePrecision?: string}): {prefix: string; stamp: string; day: boolean} {
    return {prefix: a.publishedAt ? '' : a.modifiedAt ? 'Actualizada: ' : 'Detectada: ', stamp: a.publishedAt || a.modifiedAt || a.firstSeenAt, day: !!(a.publishedAt || a.modifiedAt) && a.datePrecision === 'day'};
  }
  export function followValues(values: Pick<FormData, 'get'>, id: string, count: number): NewsFollow {
    const text = (name: string) => String(values.get(name) || '').trim();
    const matchers = Array.from({length: count}, (_,i) => ({sourceId: text('source'+i), rule: selectionRule({get: name => values.get(i+'-'+name)})})).filter(m => m.sourceId);
    return {id, name: text('name'), scope: text('scope'), enabled: !!values.get('enabled'), platforms: text('platforms').split(',').map(v => v.trim()).filter(Boolean), officialUrl: text('officialUrl'), coverage: text('coverage'), matchers};
  }

  export function selectionRule(values: Pick<FormData, 'get'>): NewsRule {
    const list = (name: string): string[] => String(values.get(name) || '').split(',').map(v => v.trim()).filter(Boolean);
    return {terms: list('terms'), excludeTerms: list('excludeTerms'), topics: list('topics'), excludeTopics: list('excludeTopics'), paths: list('paths'), excludePaths: list('excludePaths')};
  }
  export class Selection<T> {
    private generation = 0;
    current: T | null = null;
    id = '';
    begin(id: string): number { this.id = id; return ++this.generation; }
    isCurrent(token: number): boolean { return token === this.generation; }
    apply(token: number, view: T): boolean { if (token !== this.generation) return false; this.current = view; return true; }
    invalidate(): void { ++this.generation; this.id = ''; this.current = null; }
  }
  export function scrollAfterInsert(scrollTop: number, previousTop: number, nextTop: number): number {
    return Math.max(0, scrollTop + nextTop - previousTop);
  }
  export class RefreshIntent {
    private generation = 0;
    private selectPending = false;
    get version(): number { return this.generation; }
    begin(selectFirst: boolean): number { this.selectPending ||= selectFirst; return ++this.generation; }
    invalidate(): void { ++this.generation; }
    isCurrent(token: number): boolean { return token === this.generation; }
    cancelSelection(): void { this.selectPending = false; }
    consumeSelection(token: number): boolean {
      if (!this.isCurrent(token)) return false;
      const pending = this.selectPending; this.selectPending = false; return pending;
    }
  }
  export interface FocusKey { id: string; action: string; item: string; href: string; name: string; form: string }
  export function captureFocus(root: HTMLElement, active: Element | null): FocusKey | null {
    if (!active || !root.contains(active)) return null;
    const el = active as HTMLElement;
    const key = {id: el.id || '', action: el.dataset?.action || '', item: el.dataset?.id || '', href: el.getAttribute('href') || '', name: el.getAttribute('name') || '', form: (el.closest?.('form') as HTMLElement | null)?.dataset?.id || ''};
    return key.id || key.action || key.href || key.form ? key : null;
  }
  export function restoreFocus(root: HTMLElement, key: FocusKey | null): boolean {
    if (!key) return false;
    const found = [...root.querySelectorAll<HTMLElement>('button,input,select,a,[tabindex]')].find(el => {
      if (el.hidden) return false;
      if (key.id) return el.id === key.id;
      return (el.dataset?.action || '') === key.action && (el.dataset?.id || '') === key.item && (el.getAttribute('href') || '') === key.href && (el.getAttribute('name') || '') === key.name && ((el.closest?.('form') as HTMLElement | null)?.dataset?.id || '') === key.form;
    });
    if (!found) return false;
    found.focus({preventScroll: true}); return true;
  }
}
