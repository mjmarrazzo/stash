import type { EntryType } from './types';

/** Human-readable byte size, e.g. "412 B", "1.2 KB", "3.4 MB". */
export function formatSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return '—';
  if (bytes < 1024) return `${bytes} B`;
  const kb = bytes / 1024;
  if (kb < 1024) return `${kb < 10 ? kb.toFixed(1) : Math.round(kb)} KB`;
  const mb = kb / 1024;
  if (mb < 1024) return `${mb < 10 ? mb.toFixed(1) : Math.round(mb)} MB`;
  const gb = mb / 1024;
  return `${gb < 10 ? gb.toFixed(1) : Math.round(gb)} GB`;
}

export interface TimeLeft {
  /** e.g. "23 h left", "51 m left", "expired". */
  label: string;
  /** true when under 60 minutes remain (drives the warn color). */
  warn: boolean;
  expired: boolean;
}

/** Time remaining until an ISO timestamp, relative to `now` (defaults to Date.now()). */
export function timeLeft(expiresAt: string, now: number = Date.now()): TimeLeft {
  const end = new Date(expiresAt).getTime();
  const ms = end - now;
  if (!Number.isFinite(end)) return { label: '—', warn: false, expired: false };
  if (ms <= 0) return { label: 'expired', warn: true, expired: true };

  const mins = Math.floor(ms / 60000);
  if (mins < 60) return { label: `${mins} m left`, warn: true, expired: false };
  const hours = Math.floor(mins / 60);
  if (hours < 48) return { label: `${hours} h left`, warn: false, expired: false };
  const days = Math.floor(hours / 24);
  return { label: `${days} d left`, warn: false, expired: false };
}

/** Compact a Go-style duration string, dropping zero-valued units: "24h0m0s" → "24h", "10m0s" → "10m". */
export function prettyDuration(d: string): string {
  const parts = [...d.matchAll(/(\d+)(ms|[smhd])/g)].filter((m) => Number(m[1]) !== 0);
  if (parts.length === 0) return d;
  return parts.map((m) => m[1] + m[2]).join(' ');
}

/** Short uppercase tag label for an entry kind (TEXT / URL / IMAGE / FILE). */
export function kindTag(type: EntryType): string {
  switch (type) {
    case 'url':
      return 'URL';
    case 'image':
      return 'IMAGE';
    case 'file':
      return 'FILE';
    default:
      return 'TEXT';
  }
}
