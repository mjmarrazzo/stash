<script lang="ts">
  import { Clock3, Copy, Download, ExternalLink, File, Image, LinkHorizontal, QrCode, TextAlignStart, Trash } from '@lucide/svelte';
  import type { Entry } from '$lib/types';
  import { formatSize, timeLeft } from '$lib/format';
  import { entryView } from '$lib/stash';

  let { entry, now, oncopy, ondelete, onshare, onpreview }: {
    entry: Entry;
    now: number;
    oncopy: (value: string) => void;
    ondelete: (entry: Entry) => void;
    onshare?: (entry: Entry) => void;
    onpreview: (entry: Entry) => void;
  } = $props();

  const icons = { text: TextAlignStart, url: LinkHorizontal, image: Image, file: File };
  const Icon = $derived(icons[entry.type]);
  const ttl = $derived(timeLeft(entry.expiresAt, now));
  const view = $derived(entryView(entry));
</script>

<article class="flex items-center gap-1 px-2 py-3 sm:gap-4 sm:px-4 sm:py-4">
  <button
    class="flex min-w-0 flex-1 items-center gap-2.5 rounded-lg text-left hover:text-accent sm:gap-3.5"
    onclick={() => onpreview(entry)}
    aria-label="Preview {entry.title}"
  >
    <span class="tile {entry.type} grid h-9 w-9 shrink-0 place-items-center overflow-hidden rounded-[10px] bg-tint text-accent sm:h-11 sm:w-11">
      {#if entry.thumbnailUrl}
        <img src={entry.thumbnailUrl} alt="" class="h-full w-full object-cover" />
      {:else}
        <Icon size={20} />
      {/if}
    </span>
    <span class="min-w-0">
      <span class="block truncate font-medium sm:text-[15px]">{entry.title}</span>
      <span class="mt-1 flex items-center gap-1.5 whitespace-nowrap text-xs text-sub">
        <Clock3 size={13} />
        <span class:text-warn={ttl.warn}>{ttl.label}</span>
        <span class="max-[359px]:hidden">· &nbsp;{formatSize(entry.sizeBytes)}</span>
      </span>
    </span>
  </button>
  <div class="flex shrink-0 items-center sm:gap-1">
    {#if view.link}
      <a aria-label="Open" title="Open link" class="icon hidden sm:flex" href={view.link} target="_blank" rel="noreferrer"><ExternalLink size={17} /></a>
    {/if}
    {#if view.copy}
      <button aria-label="Copy" title="Copy" class="action !px-2.5 text-accent hover:bg-tint hover:text-accent" onclick={() => oncopy(view.copy!)}>
        <Copy size={17} /><span class="hidden sm:inline">Copy</span>
      </button>
    {:else}
      <a aria-label="Download" title="Download" class="action !px-2.5 text-accent hover:bg-tint hover:text-accent" href={entry.contentUrl} download={entry.filename || entry.title}>
        <Download size={17} /><span class="hidden sm:inline">Download</span>
      </a>
    {/if}
    {#if onshare}
      <button aria-label="Share QR" title="Share QR code" class="icon" onclick={() => onshare?.(entry)}><QrCode size={18} /></button>
    {/if}
    <button aria-label="Delete" title="Delete" class="icon hover:text-danger" onclick={() => ondelete(entry)}><Trash size={17} /></button>
  </div>
</article>

<style>
  .tile.url { background: #e3f1ff; color: #2166ba; }
  .tile.file { background: #fff0d7; color: #a25c00; }
  :global(.dark) .tile.url { background: #203758; color: #95c9ff; }
  :global(.dark) .tile.file { background: #453224; color: #ffbc75; }
</style>
