export type EntryType = 'text' | 'url' | 'image' | 'file';

export interface Entry {
  id: string;
  type: EntryType;
  title: string;
  body: string | null;
  url: string | null;
  filename: string | null;
  mimeType: string;
  sizeBytes: number;
  createdAt: string;
  expiresAt: string;
  shareEnabled: boolean;
  contentUrl: string;
  thumbnailUrl: string | null;
}

export interface SessionStatus {
  authRequired: boolean;
  authenticated: boolean;
}

export interface RuntimeStatus {
  activeEntries: number;
  maxUploadBytes: number;
  defaultRetention: string;
  maxRetention: string;
  shareLinksEnabled: boolean;
  lastCleanupRunAt?: string;
  lastCleanupDeleted: number;
  thumbnailMaxDimension: number;
  retentionPresets: string[];
}

export interface ShareResponse {
  token: string;
  shareUrl: string;
}

