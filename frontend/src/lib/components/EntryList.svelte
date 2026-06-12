<script lang="ts">
  import EntryCard from './EntryCard.svelte';
  import type { Entry } from '$lib/types';

  let {
    entries,
    loading = false,
    oncopy,
    ondelete,
    onshare,
    onpreview
  }: {
    entries: Entry[];
    loading?: boolean;
    oncopy: (entry: Entry) => void;
    ondelete: (entry: Entry) => void;
    onshare: (entry: Entry) => void;
    onpreview: (entry: Entry) => void;
  } = $props();
</script>

<div class="overflow-hidden rounded-card border border-edge bg-surface shadow-card">
  {#if loading}
    {#each Array(3) as _, i (i)}
      <div class="flex items-center gap-3 border-t border-edge px-4 py-3 first:border-t-0">
        <div class="skeleton h-[38px] w-[38px] shrink-0 animate-shimmer rounded-field"></div>
        <div class="flex-1 space-y-2">
          <div class="skeleton h-[11px] w-[46%] animate-shimmer rounded"></div>
          <div class="skeleton h-2 w-[27%] animate-shimmer rounded"></div>
        </div>
      </div>
    {/each}
  {:else if entries.length === 0}
    <p class="px-4 py-10 text-center text-caption text-ink-faint">No active entries</p>
  {:else}
    {#each entries as entry (entry.id)}
      <EntryCard {entry} {oncopy} {ondelete} {onshare} {onpreview} />
    {/each}
  {/if}
</div>
