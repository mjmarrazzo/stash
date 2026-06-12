<script lang="ts">
  import type { Entry } from '$lib/types';
  import { formatSize, timeLeft, kindTag } from '$lib/format';

  let {
    entry,
    oncopy,
    ondelete,
    onshare,
    onpreview
  }: {
    entry: Entry;
    oncopy: (entry: Entry) => void;
    ondelete: (entry: Entry) => void;
    onshare: (entry: Entry) => void;
    onpreview: (entry: Entry) => void;
  } = $props();

  let ttl = $derived(timeLeft(entry.expiresAt));
  const copyable = $derived(entry.type === 'text' || entry.type === 'url');
</script>

<article class="flex items-center gap-3 border-t border-edge px-4 py-3 first:border-t-0">
  <!-- leading: thumbnail or kind tag -->
  <button
    type="button"
    onclick={() => onpreview(entry)}
    aria-label="Preview {entry.title}"
    class="focus-ring flex h-[38px] w-[38px] shrink-0 items-center justify-center overflow-hidden rounded-field border border-edge bg-surface-2"
  >
    {#if entry.thumbnailUrl}
      <img src={entry.thumbnailUrl} alt="" class="h-full w-full object-cover" />
    {:else}
      <span class="font-mono text-tag uppercase text-accent">{kindTag(entry.type)}</span>
    {/if}
  </button>

  <!-- middle: title + meta -->
  <button
    type="button"
    onclick={() => onpreview(entry)}
    class="min-w-0 flex-1 text-left"
  >
    <p class="truncate text-label text-ink">{entry.title}</p>
    <p class="mt-1 font-mono text-meta text-ink-faint">
      {#if entry.sizeBytes > 0}{formatSize(entry.sizeBytes)} · {/if}<span class={ttl.warn ? 'text-warn' : ''}>{ttl.label}</span>
    </p>
  </button>

  <!-- trailing: actions -->
  <div class="flex shrink-0 items-center gap-3 font-mono text-tag">
    {#if copyable}
      <button type="button" aria-label="Copy" onclick={() => oncopy(entry)} class="text-accent hover:opacity-80">COPY</button>
    {/if}
    {#if entry.type === 'url' && entry.url}
      <a aria-label="Open" href={entry.url} target="_blank" rel="noreferrer" class="text-ink-sub hover:text-ink">OPEN</a>
    {/if}
    {#if entry.type === 'image' || entry.type === 'file'}
      <a aria-label="Download" href={entry.contentUrl} class="text-ink-sub hover:text-ink">GET</a>
    {/if}
    <button type="button" aria-label="Share QR" onclick={() => onshare(entry)} class="text-ink-sub hover:text-ink">QR</button>
    <button type="button" aria-label="Delete" onclick={() => ondelete(entry)} class="text-ink-sub hover:text-danger">DEL</button>
  </div>
</article>
