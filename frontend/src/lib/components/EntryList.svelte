<script lang="ts">
  import { SearchX } from '@lucide/svelte';
  import empty from '$lib/empty.svg';
  import EntryCard from './EntryCard.svelte';
  import type { Entry } from '$lib/types';

  let { entries, filtered, onreset, oncopy, ondelete, onshare, onpreview, now }: {
    entries: Entry[];
    filtered: boolean;
    onreset: () => void;
    oncopy: (value: string) => void;
    ondelete: (entry: Entry) => void;
    onshare?: (entry: Entry) => void;
    onpreview: (entry: Entry) => void;
    now: number;
  } = $props();
</script>

{#if entries.length}
  <div class="panel mt-4 divide-y divide-edge">
    {#each entries as entry (entry.id)}
      <EntryCard {entry} {now} {oncopy} {ondelete} {onshare} {onpreview} />
    {/each}
  </div>
{:else}
  <div class="flex flex-col items-center px-2 py-12 text-center sm:py-16" role="status">
    {#if filtered}
      <SearchX size={32} class="mb-4 text-sub" />
      <h3 class="text-lg font-semibold">No matching entries</h3>
      <button onclick={onreset} class="action text-accent">Clear filters</button>
    {:else}
      <img src={empty} alt="" width="210" height="126" class="mb-4" />
      <h3 class="text-xl font-semibold tracking-tight">Your stash is empty</h3>
      <p class="mt-1.5 max-w-[26rem] text-balance leading-relaxed text-sub">Paste text or upload a file to pick it up on another device.</p>
    {/if}
  </div>
{/if}
