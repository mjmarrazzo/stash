<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from 'lucide-svelte';

  let { open, value, title, onclose }: { open: boolean; value: string; title: string; onclose: () => void } = $props();
  let dataUrl = $state('');
  let copied = $state(false);

  $effect(() => {
    if (open && value) {
      import('qrcode').then(({ toDataURL }) =>
        toDataURL(value, { margin: 1, width: 444 }).then((next) => (dataUrl = next))
      );
    }
  });

  onMount(() => {
    dataUrl = '';
  });

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(value);
      copied = true;
      setTimeout(() => (copied = false), 1500);
    } catch {
      /* ignore */
    }
  }
</script>

{#if open}
  <button
    class="fixed inset-0 z-40 flex animate-fadeIn items-end justify-center bg-black/50 p-0 sm:items-center sm:p-4"
    aria-label="Close"
    onclick={onclose}
  ></button>
  <div
    class="fixed inset-x-0 bottom-0 z-50 animate-sheetIn rounded-t-[20px] bg-surface px-5 pb-12 pt-2.5 shadow-modal sm:inset-x-auto sm:bottom-auto sm:left-1/2 sm:top-1/2 sm:w-[330px] sm:-translate-x-1/2 sm:-translate-y-1/2 sm:animate-modalIn sm:rounded-card sm:px-5 sm:pb-5 sm:pt-5"
    role="dialog"
    aria-modal="true"
    aria-label="Share entry"
  >
    <div class="mx-auto mb-3 h-1 w-9 rounded-full bg-edge-strong sm:hidden"></div>

    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0">
        <h2 class="text-title text-ink">Share entry</h2>
        <p class="mt-0.5 truncate font-mono text-meta text-ink-sub">{title}</p>
      </div>
      <button class="focus-ring -mr-1 rounded-btn p-1 text-ink-sub hover:text-ink" type="button" onclick={onclose} aria-label="Close QR">
        <X size={18} />
      </button>
    </div>

    <div class="mt-4 grid place-items-center rounded-field border border-edge bg-surface p-3">
      {#if dataUrl}
        <img src={dataUrl} alt="QR code" class="h-[222px] w-[222px]" />
      {:else}
        <div class="skeleton h-[222px] w-[222px] animate-shimmer rounded"></div>
      {/if}
    </div>

    <div class="mt-3 flex items-center gap-2 rounded-btn border border-edge px-2.5 py-1.5">
      <input readonly value={value} class="min-w-0 flex-1 bg-transparent font-mono text-meta text-ink-sub outline-none" />
      <button type="button" onclick={copyLink} class="shrink-0 font-mono text-tag text-accent hover:opacity-80">
        {copied ? 'COPIED' : 'COPY'}
      </button>
    </div>

    <p class="mt-2 text-caption text-ink-faint">Anyone on your network with this link can view the entry.</p>
  </div>
{/if}
