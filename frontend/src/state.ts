namespace NewsState {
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
