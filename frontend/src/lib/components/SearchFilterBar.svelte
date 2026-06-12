<script lang="ts">
  import { Search } from 'lucide-svelte';

  let {
    q,
    type,
    sort,
    onchange
  }: {
    q: string;
    type: string;
    sort: string;
    onchange: (next: { q: string; type: string; sort: string }) => void;
  } = $props();

  const kinds = [
    { value: '', label: 'ALL' },
    { value: 'text', label: 'TXT' },
    { value: 'url', label: 'URL' },
    { value: 'image', label: 'IMG' },
    { value: 'file', label: 'FILE' }
  ];

  const sorts = [
    { value: 'newest', label: 'Newest' },
    { value: 'expiring', label: 'Expiring soon' },
    { value: 'largest', label: 'Largest' }
  ];

  let sortOpen = $state(false);
  const sortLabel = $derived(sorts.find((s) => s.value === sort)?.label ?? 'Newest');

  function emit(next: Partial<{ q: string; type: string; sort: string }>) {
    onchange({ q, type, sort, ...next });
  }
</script>

<div class="my-3 flex flex-wrap items-center gap-2">
  <label class="relative min-w-[180px] flex-1">
    <Search class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-ink-faint" size={16} />
    <input
      value={q}
      oninput={(event) => emit({ q: event.currentTarget.value })}
      placeholder="Search active entries"
      class="focus-ring w-full rounded-field border border-edge bg-surface py-1.5 pl-9 pr-3 text-caption text-ink placeholder:text-ink-faint"
    />
  </label>

  <div class="flex items-center gap-1 overflow-x-auto" role="group" aria-label="Filter by kind">
    {#each kinds as kind (kind.value)}
      <button
        type="button"
        onclick={() => emit({ type: kind.value })}
        aria-pressed={type === kind.value}
        class="shrink-0 rounded-chip border px-2.5 py-1.5 font-mono text-tag transition-colors {type === kind.value
          ? 'border-ink bg-ink text-page'
          : 'border-edge text-ink-sub hover:border-edge-strong'}"
      >{kind.label}</button>
    {/each}
  </div>

  <div class="relative">
    <button
      type="button"
      onclick={() => (sortOpen = !sortOpen)}
      class="focus-ring rounded-field border border-edge bg-surface px-3 py-1.5 text-caption text-ink-sub hover:border-edge-strong"
    >{sortLabel} ▾</button>
    {#if sortOpen}
      <div
        class="absolute right-0 z-20 mt-1 w-40 animate-modalIn rounded-field border border-edge bg-surface p-1 shadow-pop"
        role="menu"
      >
        {#each sorts as option (option.value)}
          <button
            type="button"
            role="menuitemradio"
            aria-checked={sort === option.value}
            onclick={() => { emit({ sort: option.value }); sortOpen = false; }}
            class="block w-full rounded-btn px-2.5 py-1.5 text-left text-caption transition-colors hover:bg-surface-2 {sort === option.value
              ? 'text-accent'
              : 'text-ink-sub'}"
          >{option.label}</button>
        {/each}
      </div>
    {/if}
  </div>
</div>
