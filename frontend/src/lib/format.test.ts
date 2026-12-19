import { describe, expect, it } from 'vitest';
import { formatSize, timeLeft, kindTag } from './format';

describe('formatSize', () => {
  it('formats bytes', () => {
    expect(formatSize(412)).toBe('412 B');
  });
  it('formats KB with one decimal under 10', () => {
    expect(formatSize(1536)).toBe('1.5 KB');
  });
  it('formats MB', () => {
    expect(formatSize(5 * 1024 * 1024)).toBe('5.0 MB');
  });
  it('handles invalid input', () => {
    expect(formatSize(-1)).toBe('—');
  });
});

describe('timeLeft', () => {
  const now = Date.UTC(2026, 5, 12, 12, 0, 0);

  it('marks under an hour as warn (minutes)', () => {
    const r = timeLeft(new Date(now + 51 * 60_000).toISOString(), now);
    expect(r).toEqual({ label: '51m left', warn: true, expired: false });
  });
  it('reports hours without warn', () => {
    const r = timeLeft(new Date(now + 23 * 3_600_000).toISOString(), now);
    expect(r).toEqual({ label: '23h left', warn: false, expired: false });
  });
  it('reports days past 48h', () => {
    const r = timeLeft(new Date(now + 7 * 24 * 3_600_000).toISOString(), now);
    expect(r.label).toBe('7d left');
  });
  it('flags expired', () => {
    const r = timeLeft(new Date(now - 1000).toISOString(), now);
    expect(r).toEqual({ label: 'expired', warn: true, expired: true });
  });
});

describe('kindTag', () => {
  it('uppercases kinds', () => {
    expect(kindTag('url')).toBe('URL');
    expect(kindTag('text')).toBe('TEXT');
    expect(kindTag('image')).toBe('IMAGE');
    expect(kindTag('file')).toBe('FILE');
  });
});

it('shows a full day immediately after saving and never shows zero minutes', () => {
  const now = Date.UTC(2026, 5, 12, 12);
  expect(timeLeft(new Date(now + 86400000 - 1).toISOString(), now).label).toBe('24h left');
  expect(timeLeft(new Date(now + 1).toISOString(), now).label).toBe('<1m left');
});
