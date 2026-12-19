import { describe, expect, it } from 'vitest';
import { draftState, entryView, orderEntries, pasteTarget, retentionOptions, shareLink } from './stash';

describe('composer', () => {
  it('keeps whitespace and pending submissions out of the save action', () => {
    expect(draftState('   ', false)).toEqual({ value: '', canSave: false });
    expect(draftState('hello', true).canSave).toBe(false);
    expect(draftState(' hello ', false)).toEqual({ value: 'hello', canSave: true });
  });

  it('shows the configured default once and omits presets above the maximum', () => {
    const presets = ['10m0s', '1h0m0s', '24h0m0s', '168h0m0s'];
    expect(retentionOptions(presets, '24h0m0s', '168h0m0s').map(o => o.label))
      .toEqual(['10 minutes', '1 hour', '24 hours', '7 days']);
    expect(retentionOptions(presets, '1h30m0s', '1h30m0s').map(o => o.value))
      .toEqual(['10m0s', '1h0m0s', '1h30m0s']);
    expect(retentionOptions([], '45.5s', '1m0s')).toEqual([{ value: '45.5s', label: '45.5s' }]);
  });
});

describe('entries', () => {
  const newest = { expiresAt: '2026-01-02T00:00:00Z', sizeBytes: 1 };
  const older = { expiresAt: '2026-01-01T01:00:00Z', sizeBytes: 3 };
  const oldest = { expiresAt: '2026-01-01T00:00:00Z', sizeBytes: 2 };

  it('preserves server order when switching sorts', () => {
    const entries = [newest, older, oldest];
    expect(orderEntries(entries, 'expiring')).toEqual([oldest, older, newest]);
    expect(orderEntries(entries, 'largest')).toEqual([older, oldest, newest]);
    expect(orderEntries(entries, 'newest')).toEqual([newest, older, oldest]);
  });

  it('selects the copy or download action by kind', () => {
    const content = { body: 'text', url: 'https://example.com' };
    expect(entryView({ type: 'text', ...content }).copy).toBe('text');
    expect(entryView({ type: 'url', ...content }).copy).toBe(content.url);
    expect(entryView({ type: 'image', ...content })).toMatchObject({ copy: null, image: true });
    expect(entryView({ type: 'file', ...content })).toMatchObject({ copy: null, image: false });
  });

  it('links directly to shared content and respects the public URL', () => {
    expect(shareLink('/s/token', 'http://host:8080')).toBe('http://host:8080/s/token/content');
    expect(shareLink('https://stash.local/s/token', 'http://host:8080')).toBe('https://stash.local/s/token/content');
  });
});

describe('pasteTarget', () => {
  it('leaves native edits alone and redirects page pastes to the composer', () => {
    expect(pasteTarget('other', true, false)).toBe('native');
    expect(pasteTarget('editor', false, false)).toBe('native');
    expect(pasteTarget('page', false, true)).toBe('native');
    expect(pasteTarget('editor', true, false)).toBe('upload');
    expect(pasteTarget('page', true, false)).toBe('upload');
    expect(pasteTarget('page', false, false)).toBe('draft');
  });
});
