<script lang="ts">
  import {
    ArrowDownWideNarrow, ChevronDown, File, Image, Layers, LinkHorizontal, Search, TextAlignStart, Trash
  } from '@lucide/svelte';
  import type { Sort } from '$lib/stash';

  let { q = $bindable(), type = $bindable(), sort = $bindable(), count, onclear }: {
    q: string;
    type: string;
    sort: Sort;
    count: number;
    onclear: () => void;
  } = $props();

  const kinds = [
    { value: '', label: 'All', icon: Layers },
    { value: 'text', label: 'Text', icon: TextAlignStart },
    { value: 'url', label: 'Links', icon: LinkHorizontal },
    { value: 'image', label: 'Images', icon: Image },
    { value: 'file', label: 'Files', icon: File }
  ];
  const sorts = { newest: 'Newest first', expiring: 'Expiring soon', largest: 'Largest first' };
</script>

<div class="mb-4 mt-9 flex flex-wrap items-center gap-2 sm:mb-3 sm:mt-11 sm:gap-3">
  <h2 class="mr-auto flex items-center gap-2.5 text-[21px] font-semibold tracking-tight sm:text-2xl">
    Your stash
    <span class="rounded-lg bg-tint px-2.5 py-0.5 text-sm font-semibold tabular-nums text-accent">{count}</span>
  </h2>
  <label class="field order-last h-10 w-full sm:order-none sm:w-[218px]">
    <Search size={17} />
    <input
      type="search"
      bind:value={q}
      aria-label="Search entries"
      placeholder="Search entries…"
      class="min-w-0 flex-1 bg-transparent text-base text-ink outline-none sm:text-sm"
    />
  </label>
  <label class="select -mr-2 !px-2 text-[13px] sm:mr-0 sm:border sm:border-edge sm:bg-surface sm:!px-3 sm:text-sm">
    <ArrowDownWideNarrow size={16} />
    {sorts[sort]}
    <ChevronDown size={15} />
    <select aria-label="Sort entries" bind:value={sort}>
      {#each Object.entries(sorts) as [key, label]}
        <option value={key}>{label}</option>
      {/each}
    </select>
  </label>
</div>

<div class="flex items-center justify-between gap-1 border-b border-edge">
  <div role="group" aria-label="Filter by kind" class="flex flex-1 justify-between sm:justify-start sm:gap-3">
    {#each kinds as kind}
      <button
        class="-mb-px flex h-11 items-center justify-center gap-2 border-b-2 border-transparent px-1 text-[13px] font-medium text-sub hover:text-ink aria-pressed:border-accent aria-pressed:text-accent sm:px-3 sm:text-sm"
        onclick={() => (type = kind.value)}
        aria-pressed={type === kind.value}
      >
        <kind.icon size={16} class="hidden sm:block" />{kind.label}
      </button>
    {/each}
  </div>
  {#if count}
    <button title="Clear all" aria-label="Clear all" class:invisible={!!q || !!type} class="action !px-2 hover:text-danger" onclick={onclear}>
      <Trash size={15} /><span class="hidden text-[13px] sm:inline">Clear all</span>
    </button>
  {/if}
</div>
