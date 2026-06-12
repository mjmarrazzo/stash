<script lang="ts">
  import type { RuntimeStatus } from '$lib/types';
  import { formatSize, prettyDuration } from '$lib/format';

  let {
    status,
    authRequired = false
  }: { status: RuntimeStatus | null; authRequired?: boolean } = $props();

  function cleanupLabel(s: RuntimeStatus): string {
    if (!s.lastCleanupRunAt) return '—';
    const when = new Date(s.lastCleanupRunAt).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    return `${when} · ${s.lastCleanupDeleted}`;
  }
</script>

{#if status}
  <div class="space-y-4">
    <section class="rounded-card border border-edge bg-surface p-4 shadow-card">
      <h2 class="mb-3 font-mono text-tag uppercase tracking-wider text-ink-faint">STATUS</h2>
      <dl class="space-y-2.5">
        <div class="flex items-baseline justify-between">
          <dt class="text-caption text-ink-sub">Active entries</dt>
          <dd class="font-mono text-[12px] text-ink">{status.activeEntries}</dd>
        </div>
        <div class="flex items-baseline justify-between">
          <dt class="text-caption text-ink-sub">Default retention</dt>
          <dd class="font-mono text-[12px] text-ink">{prettyDuration(status.defaultRetention)}</dd>
        </div>
        <div class="flex items-baseline justify-between">
          <dt class="text-caption text-ink-sub">Max retention</dt>
          <dd class="font-mono text-[12px] text-ink">{prettyDuration(status.maxRetention)}</dd>
        </div>
        <div class="flex items-baseline justify-between">
          <dt class="text-caption text-ink-sub">Max upload</dt>
          <dd class="font-mono text-[12px] text-ink">{formatSize(status.maxUploadBytes)}</dd>
        </div>
        <div class="flex items-center justify-between">
          <dt class="text-caption text-ink-sub">Share links</dt>
          <dd>
            <span
              class="inline-flex h-4 w-7 items-center rounded-full p-0.5 transition-colors {status.shareLinksEnabled
                ? 'bg-accent'
                : 'bg-edge-strong'}"
              aria-label={status.shareLinksEnabled ? 'enabled' : 'disabled'}
            >
              <span
                class="h-3 w-3 rounded-full bg-surface transition-transform {status.shareLinksEnabled ? 'translate-x-3' : ''}"
              ></span>
            </span>
          </dd>
        </div>
        <div class="flex items-baseline justify-between">
          <dt class="text-caption text-ink-sub">Auth</dt>
          <dd class="font-mono text-[12px] text-ink-faint">{authRequired ? 'on' : 'off'}</dd>
        </div>
      </dl>
    </section>

    <section class="rounded-card border border-edge bg-surface p-4 shadow-card">
      <h2 class="mb-3 font-mono text-tag uppercase tracking-wider text-ink-faint">SERVER</h2>
      <dl class="space-y-2.5">
        <div class="flex items-baseline justify-between">
          <dt class="text-caption text-ink-sub">Last cleanup</dt>
          <dd class="font-mono text-[11px] text-ink">{cleanupLabel(status)}</dd>
        </div>
        <div class="flex items-baseline justify-between">
          <dt class="text-caption text-ink-sub">Thumbnail max</dt>
          <dd class="font-mono text-[11px] text-ink">{status.thumbnailMaxDimension}px</dd>
        </div>
      </dl>
    </section>
  </div>
{/if}
