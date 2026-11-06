interface NewsCategory { parentId?: string; id: string; name: string; rank: number }
interface NewsSource { id: string; name: string; url: string; enabled: boolean; kind: string; verified: boolean; note?: string; credentialRef?: string }
interface NewsStatus { sourceId: string; lastAttemptAt: string | null; lastSuccessAt: string | null; latestPublishedAt: string | null; latestUpdatedAt?: string | null; nextAttemptAt: string | null; errorCode: string }
interface NewsRule { terms?: string[] | null; excludeTerms?: string[]; topics?: string[]; excludeTopics?: string[]; paths?: string[]; excludePaths?: string[] }
interface NewsAssignment { sourceId: string; categoryId: string; rule: NewsRule }
interface NewsFollow { id: string; name: string; scope: string; enabled: boolean; platforms: string[]; officialUrl: string; coverage?: string; matchers: {sourceId: string; rule: NewsRule}[] }
interface NewsBootstrap { translationConfigured?: boolean; translationKeySource?: string; translationUsage?: {month: string; used: number; limit: number}; follows: NewsFollow[]; featureCategories: Record<string,string>; categories: NewsCategory[]; sources: NewsSource[]; statuses: NewsStatus[]; assignments: NewsAssignment[]; revision: number; guardianConfigured: boolean }
interface NewsRow { modifiedAt?: string|null; datePrecision?: string; followNames?: string[]; id: string; title: string; url: string; excerpt: string; sourceName: string; categoryIds: string[]; categoryNames: string[]; contentKind: 'body'|'excerpt'|'link'; publishedAt: string|null; firstSeenAt: string; saved: boolean }
interface NewsArticle { modifiedAt?: string|null; datePrecision?: string; id: string; title: string; url: string; excerpt: string; bodyHtml: string; publishedAt: string|null; firstSeenAt: string; contentKind: string; language: string }
interface NewsTranslation {view: NewsView; cached: boolean; provider: string}
interface NewsView { contentHash?: string; article: NewsArticle; sourceName: string; notice: string }
interface NewsPage { items: NewsRow[]; nextCursor: string }
interface FeedChoice { url: string; title: string; format: string }
interface NewspaperSelection {categoryIds: string[]; sourceIds: string[]; limit: number}
interface NewspaperItem {article: NewsArticle; sourceName: string; section: string; categoryIds: string[]; imageKey?: string; imageCaption?: string; imageCredit?: string; method: string; contentHash: string}
interface NewspaperEdition {id: string; title: string; createdAt: string; kept: boolean; selection: NewspaperSelection; items: NewspaperItem[]; examined: number; omitted: number}
interface NewspaperSummary {id: string; title: string; createdAt: string; kept: boolean; count: number}
interface NewspaperImage {key: string; dataUrl: string; width: number; height: number; sourceUrl: string}
interface Window {
  webkit?: { messageHandlers: { native: { postMessage(message: string): void } } };
  __nativeReceive?: (response: {id: number; result: unknown; error?: string}) => void;
  __nativeEvent?: (event: {revision: number; kind: string}) => void;
}
namespace NewsAPI {
  let sequence = 0;
  const pending = new Map<number, {resolve(value: unknown): void; reject(error: Error): void; timer: ReturnType<typeof setTimeout>}>();
  export function call<T = unknown>(method: string, args: unknown = {}): Promise<T> {
    return new Promise<T>((resolve, reject) => {
      if (!window.webkit?.messageHandlers.native) { reject(new Error('Abre Mi Noticiero desde su aplicación de escritorio. Esta página no está conectada al núcleo Go.')); return; }
      const id = ++sequence;
      const timer = setTimeout(() => { pending.delete(id); reject(new Error('La operación está tardando demasiado. Puedes seguir navegando.')); }, 65000);
      pending.set(id, {resolve: value => resolve(value as T), reject, timer});
      window.webkit.messageHandlers.native.postMessage(JSON.stringify({id, method, args}));
    });
  }
  if (typeof window !== 'undefined') window.__nativeReceive = response => {
    const request = pending.get(response.id); if (!request) return;
    clearTimeout(request.timer); pending.delete(response.id);
    if (response.error) request.reject(new Error(response.error)); else request.resolve(response.result);
  };
}
