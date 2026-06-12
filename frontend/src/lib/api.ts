import type { Entry, RuntimeStatus, SessionStatus, ShareResponse } from './types';

export type Fetcher = typeof fetch;

export class ApiError extends Error {
  code: string;
  status: number;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
  }
}

export interface CreateTextRequest {
  body: string;
  retention: string;
  share: boolean;
}

export interface ListFilters {
  type?: string;
  q?: string;
  sort?: string;
  limit?: number;
  offset?: number;
}

export async function createTextEntry(input: CreateTextRequest, fetcher: Fetcher = fetch): Promise<Entry> {
  return apiRequest<Entry>(
    '/api/entries/text',
    {
      method: 'POST',
      body: JSON.stringify({ body: input.body, retention: input.retention, share: input.share })
    },
    fetcher
  );
}

export async function uploadEntry(file: File, retention: string, share: boolean, fetcher: Fetcher = fetch): Promise<Entry> {
  const form = new FormData();
  form.set('file', file);
  form.set('retention', retention);
  form.set('share', String(share));
  return apiRequest<Entry>('/api/entries/upload', { method: 'POST', body: form }, fetcher);
}

export async function listEntries(filters: ListFilters = {}, fetcher: Fetcher = fetch): Promise<Entry[]> {
  const params = new URLSearchParams();
  if (filters.type) params.set('type', filters.type);
  if (filters.q) params.set('q', filters.q);
  if (filters.sort) params.set('sort', filters.sort);
  if (filters.limit) params.set('limit', String(filters.limit));
  if (filters.offset) params.set('offset', String(filters.offset));
  const path = `/api/entries${params.toString() ? `?${params}` : ''}`;
  const response = await apiRequest<{ entries: Entry[] }>(path, {}, fetcher);
  return response.entries;
}

export async function deleteEntry(id: string, fetcher: Fetcher = fetch): Promise<void> {
  await apiRequest<void>(`/api/entries/${id}`, { method: 'DELETE' }, fetcher);
}

export async function clearEntries(fetcher: Fetcher = fetch): Promise<{ deleted: number }> {
  return apiRequest<{ deleted: number }>('/api/entries/clear', { method: 'POST' }, fetcher);
}

export async function createShare(id: string, fetcher: Fetcher = fetch): Promise<ShareResponse> {
  return apiRequest<ShareResponse>(`/api/entries/${id}/share`, { method: 'POST' }, fetcher);
}

export async function sessionStatus(fetcher: Fetcher = fetch): Promise<SessionStatus> {
  return apiRequest<SessionStatus>('/api/session', {}, fetcher);
}

export async function login(secret: string, fetcher: Fetcher = fetch): Promise<SessionStatus> {
  await apiRequest<{ authenticated: boolean }>(
    '/api/session',
    {
      method: 'POST',
      body: JSON.stringify({ secret })
    },
    fetcher
  );
  return sessionStatus(fetcher);
}

export async function logout(fetcher: Fetcher = fetch): Promise<void> {
  await apiRequest<void>('/api/session', { method: 'DELETE' }, fetcher);
}

export async function runtimeStatus(fetcher: Fetcher = fetch): Promise<RuntimeStatus> {
  return apiRequest<RuntimeStatus>('/api/status', {}, fetcher);
}

async function apiRequest<T>(path: string, init: RequestInit, fetcher: Fetcher): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body && !(init.body instanceof FormData) && !headers.has('content-type')) {
    headers.set('content-type', 'application/json');
  }
  const response = await fetcher(path, { credentials: 'same-origin', ...init, headers });
  if (!response.ok) {
    const payload = await readJSON<{ error?: { code?: string; message?: string } }>(response);
    throw new ApiError(
      response.status,
      payload?.error?.code ?? 'request_failed',
      payload?.error?.message ?? response.statusText
    );
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return readJSON<T>(response);
}

async function readJSON<T>(response: Response): Promise<T> {
  const text = await response.text();
  if (!text) {
    return undefined as T;
  }
  return JSON.parse(text) as T;
}

