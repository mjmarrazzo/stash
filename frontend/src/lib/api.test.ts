import { describe, expect, it, vi } from 'vitest';
import { ApiError, createTextEntry, listEntries } from './api';

describe('api client', () => {
  it('creates text entries with retention and share options', async () => {
    const fetcher = vi.fn(async () =>
      new Response(
        JSON.stringify({
          id: 'entry1',
          type: 'text',
          title: 'hello',
          body: 'hello',
          mimeType: 'text/plain',
          sizeBytes: 5,
          createdAt: '2026-06-07T12:00:00Z',
          expiresAt: '2026-06-07T13:00:00Z',
          shareEnabled: false,
          contentUrl: '/api/entries/entry1/content',
          thumbnailUrl: null
        }),
        { status: 201, headers: { 'content-type': 'application/json' } }
      )
    );

    const entry = await createTextEntry({ body: 'hello', retention: '1h', share: false }, fetcher);

    expect(entry.id).toBe('entry1');
    expect(fetcher).toHaveBeenCalledWith(
      '/api/entries/text',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ body: 'hello', retention: '1h', share: false })
      })
    );
  });

  it('returns listed entries', async () => {
    const fetcher = vi.fn(async () =>
      new Response(JSON.stringify({ entries: [] }), {
        status: 200,
        headers: { 'content-type': 'application/json' }
      })
    );

    await expect(listEntries({ type: 'text', q: 'hello' }, fetcher)).resolves.toEqual([]);
    expect(fetcher).toHaveBeenCalledWith('/api/entries?type=text&q=hello', expect.any(Object));
  });

  it('throws typed API errors', async () => {
    const fetcher = vi.fn(async () =>
      new Response(JSON.stringify({ error: { code: 'invalid_request', message: 'bad request' } }), {
        status: 400,
        headers: { 'content-type': 'application/json' }
      })
    );

    await expect(createTextEntry({ body: '', retention: '1h', share: false }, fetcher)).rejects.toMatchObject({
      code: 'invalid_request',
      status: 400
    } satisfies Partial<ApiError>);
  });
});
