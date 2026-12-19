<script lang="ts">
  import { Copy, Download, ExternalLink, QrCode, Trash2 } from 'lucide-svelte';
  import { formatSize } from '$lib/format';
  import { entryView } from '$lib/stash';
  import type { Entry } from '$lib/types';
  import Dialog from './Dialog.svelte';

  let { entry, onclose, oncopy, onshare, ondelete, feedback }: {
    entry: Entry;
    onclose: () => void;
    oncopy: (value: string) => void;
    onshare?: (entry: Entry) => void;
    ondelete: (entry: Entry) => void;
    feedback: string;
  } = $props();
  const view = $derived(entryView(entry));
</script>

<Dialog title={entry.title} {onclose} wide>
  {#if view.image}
    <img src={entry.contentUrl} alt={entry.title} class="h-[min(55dvh,420px)] w-full rounded-xl bg-muted object-contain" />
  {:else if view.link}
    <a class="flex items-center gap-2 break-all text-accent underline" href={view.link} target="_blank" rel="noreferrer">
      {view.link}<ExternalLink size={16} />
    </a>
  {:else if view.copy}
    <pre class="max-h-[50dvh] overflow-auto whitespace-pre-wrap break-words rounded-xl bg-muted p-4">{view.copy}</pre>
  {:else}
    <p class="break-words text-sub">{entry.filename} · {formatSize(entry.sizeBytes)}</p>
  {/if}
  <div class="mt-5 flex flex-wrap items-center gap-1 border-t border-edge pt-4">
    {#if view.copy}
      <button class="primary" onclick={() => oncopy(view.copy!)}><Copy size={16} />Copy</button>
    {:else}
      <a class="primary" href={entry.contentUrl} download={entry.filename || entry.title}><Download size={16} />Download</a>
    {/if}
    {#if onshare}
      <button class="icon" title="Share QR code" aria-label="Share QR" onclick={() => onshare?.(entry)}><QrCode size={18} /></button>
    {/if}
    <button class="icon ml-auto hover:text-danger" title="Delete" aria-label="Delete" onclick={() => ondelete(entry)}><Trash2 size={17} /></button>
  </div>
  {#if feedback}<div class="feedback" role="status">{feedback}</div>{/if}
</Dialog>
