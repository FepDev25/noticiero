namespace NewspaperState {
  export interface Item {article: {id: string; title: string}; section: string; imageKey?: string}
  export function pages<T extends Item>(items: T[]): T[][] {
    const seen = new Set<string>(), unique = items.filter(i => !seen.has(i.article.id) && !!seen.add(i.article.id));
    const result: T[][] = [];
    for (let i = 0; i < unique.length; i += 6) result.push(unique.slice(i, i + 6));
    return result;
  }
  export function compose<T extends Item>(items: T[]): {lead: T|null; secondary: T|null; briefs: T[]; bottom: T[]} {
    const lead = items.find(i => i.section === items[0]?.section && i.imageKey) || items[0] || null;
    const rest = items.filter(i => i !== lead), secondary = rest.find(i => i.imageKey) || rest[0] || null;
    const other = rest.filter(i => i !== secondary);
    return {lead, secondary, briefs: other.slice(0, 2), bottom: other.slice(2)};
  }
}
