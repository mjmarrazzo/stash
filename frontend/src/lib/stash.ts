import { prettyDuration } from './format';
import type { Entry } from './types';

export function draftState(body: string, pending: boolean) {
  const value = body.trim();
  return { value, canSave: !!value && !pending };
}

const units = { h: 3600, m: 60, s: 1, ms: 0.001, 'µs': 1e-6, ns: 1e-9 };

function seconds(duration: string) {
  return [...duration.matchAll(/([\d.]+)(ms|µs|ns|h|m|s)/g)]
    .reduce((sum, [, value, unit]) => sum + Number(value) * units[unit as keyof typeof units], 0);
}

const labels: Record<string, string> = {
  '10m': '10 minutes', '1h': '1 hour', '24h': '24 hours', '168h': '7 days'
};

export function retentionOptions(presets: string[], defaultRetention: string, max: string) {
  const limit = seconds(max);
  return [...new Set([...presets, defaultRetention])]
    .filter(value => seconds(value) <= limit)
    .sort((a, b) => seconds(a) - seconds(b))
    .map(value => ({ value, label: labels[prettyDuration(value)] ?? value }));
}

export type Sort = 'newest' | 'expiring' | 'largest';

export function orderEntries<T extends Pick<Entry, 'expiresAt' | 'sizeBytes'>>(entries: T[], sort: Sort) {
  if (sort === 'expiring') return [...entries].sort((a, b) => Date.parse(a.expiresAt) - Date.parse(b.expiresAt));
  if (sort === 'largest') return [...entries].sort((a, b) => b.sizeBytes - a.sizeBytes);
  return entries;
}

export function entryView(entry: Pick<Entry, 'type' | 'body' | 'url'>) {
  const copy = entry.type === 'text' ? entry.body : entry.type === 'url' ? entry.url : null;
  return { copy, image: entry.type === 'image', link: entry.type === 'url' ? entry.url : null };
}

export function shareLink(path: string, origin: string) {
  // The bare share endpoint returns API metadata.
  return new URL(path + '/content', origin).href;
}

export function pasteTarget(focus: 'editor' | 'other' | 'page', hasFiles: boolean, busy: boolean) {
  if (busy || focus === 'other') return 'native';
  if (hasFiles) return 'upload';
  return focus === 'editor' ? 'native' : 'draft';
}
