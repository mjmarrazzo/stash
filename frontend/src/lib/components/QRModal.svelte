<script lang="ts">
  import { copyText } from '$lib/clipboard';
  import { onMount } from 'svelte';
  import { Check, Copy } from '@lucide/svelte';
  import Dialog from './Dialog.svelte';
  import { createShare } from '$lib/api';
  import { shareLink } from '$lib/stash';
  import type { Entry } from '$lib/types';

  let { entry, onclose, onshared }: {
    entry: Entry;
    onclose: () => void;
    onshared: (id: string) => void;
  } = $props();

  let value = $state('');
  let dataUrl = $state('');
  let feedback = $state('');
  let error = $state('');
  let loading = $state(false);
  let field = $state<HTMLInputElement>();

  onMount(() => {
    if (!entry.shareEnabled) generate();
  });

  async function generate() {
    loading = true;
    try {
      const result = await createShare(entry.id);
      onshared(entry.id);
      value = shareLink(result.shareUrl, window.location.origin);
      const { toDataURL } = await import('qrcode');
      dataUrl = await toDataURL(value, { margin: 3, width: 448 });
    } catch {
      error = value ? 'QR code unavailable. Copy the link below.' : 'Could not share this entry. Refresh and try again.';
    } finally {
      loading = false;
    }
  }

  async function copyLink() {
    try {
      await copyText(value);
      feedback = 'Copied';
    } catch {
      field?.select();
      feedback = 'Copy the selected link manually.';
    }
  }
</script>

<Dialog title="Share entry" {onclose}>
  <p class="truncate text-sub">{entry.title}</p>
  {#if error}<p role="alert" class="mt-4 text-danger">{error}</p>{/if}
  {#if loading || value}
    <div class="mx-auto my-4 grid overflow-hidden aspect-square w-56 max-w-full place-items-center rounded-xl bg-white">
      {#if dataUrl}
        <img src={dataUrl} alt="QR code" width="224" height="224" />
      {:else if loading}
        <span class="text-gray-600">Creating QR code…</span>
      {/if}
    </div>
    <div class="field !pr-0">
      <input
        bind:this={field}
        readonly
        aria-label="Share link"
        {value}
        class="min-w-0 flex-1 bg-transparent text-ink outline-none"
        onfocus={() => field?.select()}
      />
      <button class="icon text-accent" aria-label="Copy link" disabled={!value} onclick={copyLink}>
        {#if feedback === 'Copied'}<Check size={17} />{:else}<Copy size={17} />{/if}
      </button>
    </div>
    <p class="mt-3 min-h-10 text-[13px] leading-5 text-sub" role="status">
      {feedback || 'Anyone who can reach this server can use the link until the entry expires.'}
    </p>
  {:else if !error}
    <p class="mt-4">Creating a new QR code will disable the previous share link.</p>
    <div class="mt-5 flex justify-end gap-2">
      <button class="action" onclick={onclose}>Cancel</button>
      <button class="primary" onclick={generate}>Replace link</button>
    </div>
  {/if}
</Dialog>
