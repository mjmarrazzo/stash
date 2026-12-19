import { describe, expect, it } from 'vitest';
import { updatedModal, markShared, streamAction, shouldPoll, syncLabel } from './live';

describe('live updates', () => {
  it('catches up on connection and invalidates on writes without fetching on heartbeats', () => {
    expect(streamAction('ready')).toBe('refresh');
    expect(streamAction('changed')).toBe('refresh');
    expect(streamAction('ping')).toBe('heartbeat');
    expect(streamAction('unrecognized')).toBe('ignore');
  });

  it('polls only while disconnected or retrying a failed refresh', () => {
    expect(shouldPoll(true, '')).toBe(false);
    expect(shouldPoll(false, '')).toBe(true);
    expect(shouldPoll(true, 'Request failed')).toBe(true);
  });

  it('distinguishes a dropped stream from a failed API request', () => {
    expect(syncLabel(true, '')).toBe('Live');
    expect(syncLabel(false, '')).toBe('Polling');
    expect(syncLabel(false, 'Request failed')).toBe('Offline');
    expect(syncLabel(true, 'Request failed')).toBe('Offline');
  });
});

it('marks a new share immediately without changing other entries', () => {
  const entries = [{ id: 'a', shareEnabled: false }, { id: 'b', shareEnabled: false }];
  expect(markShared(entries, 'b')).toEqual([entries[0], { id: 'b', shareEnabled: true }]);
  expect(entries[1].shareEnabled).toBe(false);
});

it('keeps open entry details current and dismisses removed entries', () => {
  const entry = { id: 'a', shareEnabled: false };
  const shared = { ...entry, shareEnabled: true };
  expect(updatedModal({ kind: 'preview', entry }, [shared])).toEqual({ kind: 'preview', entry: shared });
  expect(updatedModal({ kind: 'qr', entry }, [])).toBeUndefined();
  expect(updatedModal({ kind: 'status' }, [])).toEqual({ kind: 'status' });
  expect(updatedModal(undefined, [])).toBeUndefined();
});
