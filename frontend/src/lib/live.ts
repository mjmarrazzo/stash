export function streamAction(message: string) {
  if (message === 'ready' || message === 'changed') return 'refresh';
  if (message === 'ping') return 'heartbeat';
  return 'ignore';
}

export function shouldPoll(live: boolean, loadError: string) {
  return !live || !!loadError;
}

export function syncLabel(live: boolean, loadError: string) {
  if (loadError) return 'Offline';
  return live ? 'Live' : 'Polling';
}

export function markShared<T extends { id: string; shareEnabled: boolean }>(entries: T[], id: string): T[] {
  return entries.map(entry => entry.id === id ? { ...entry, shareEnabled: true } : entry);
}

export type Modal<T> = { kind: 'status' | 'clear' } | { kind: 'preview' | 'qr'; entry: T };

export function updatedModal<T extends { id: string }>(modal: Modal<T> | undefined, entries: T[]): Modal<T> | undefined {
  if (!modal || !('entry' in modal)) return modal;
  const entry = entries.find(item => item.id === modal.entry.id);
  return entry && { kind: modal.kind, entry };
}
