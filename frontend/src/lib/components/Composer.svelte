<script lang="ts">
  import { ChevronDown, Clock3, CornerDownLeft, Paperclip, CloudUpload, X } from '@lucide/svelte';
  import { draftState, pasteTarget, retentionOptions } from '$lib/stash';
  import type { RuntimeStatus } from '$lib/types';
  import { formatSize } from '$lib/format';

  let { creating, status, oncreate, onupload }: {
    creating: boolean;
    status: RuntimeStatus;
    oncreate: (body: string, retention: string) => Promise<boolean>;
    onupload: (files: File[], retention: string) => void;
  } = $props();

  let body = $state('');
  let selected = $state('');
  let dragging = $state(false);
  let editor: HTMLTextAreaElement;
  let picker: HTMLInputElement;
  const draft = $derived(draftState(body, creating));
  const options = $derived(retentionOptions(status.retentionPresets, status.defaultRetention, status.maxRetention));
  const retention = $derived(selected || status.defaultRetention);
  const label = $derived(options.find(o => o.value === retention)?.label);

  async function submit() {
    if (!draft.canSave) return;
    if (await oncreate(draft.value, retention)) body = '';
  }

  function upload(files?: FileList | null) {
    if (files?.length && !creating) onupload(Array.from(files), retention);
  }

  function paste(event: ClipboardEvent) {
    const data = event.clipboardData;
    if (!data) return;
    const target = event.target;
    const other = target instanceof Element && target.closest('input, dialog, [contenteditable]');
    const focus = target === editor ? 'editor' : other ? 'other' : 'page';
    const action = pasteTarget(focus, data.files.length > 0, creating);
    if (action === 'upload') {
      event.preventDefault();
      upload(data.files);
    } else if (action === 'draft') {
      event.preventDefault();
      body += data.getData('text/plain');
      editor.focus();
    }
  }
</script>

<svelte:window onpaste={paste} />

<section
  aria-label="Create entry"
  class="panel relative p-3 sm:p-4"
  class:dragging
  ondragover={(event) => { event.preventDefault(); dragging = true; }}
  ondragleave={() => (dragging = false)}
  ondrop={(event) => {
    event.preventDefault();
    dragging = false;
    upload(event.dataTransfer?.files);
  }}
>
  {#if dragging}
    <div class="pointer-events-none absolute inset-0 z-10 flex items-center justify-center gap-2 rounded-2xl border-2 border-dashed border-accent bg-tint font-medium text-accent">
      <CloudUpload size={22} /> Drop to upload
    </div>
  {/if}
  <textarea
    bind:this={editor}
    bind:value={body}
    aria-label="New stash"
    placeholder="Paste text, links, or files…"
    readonly={creating}
    class="block h-[105px] w-full resize-none bg-transparent pb-3 pl-1.5 pr-8 pt-1.5 text-base leading-relaxed outline-none sm:pl-2 sm:text-lg"
    onkeydown={(event) => {
      if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
        event.preventDefault();
        submit();
      }
    }}
  ></textarea>
  {#if body}
    <button
      type="button"
      aria-label="Clear draft"
      title="Clear draft"
      disabled={creating}
      class="icon absolute right-3 top-3"
      onclick={() => { body = ''; editor.focus(); }}
    ><X size={18} /></button>
  {/if}
  <div class="flex items-center gap-1 sm:gap-2">
    <input
      hidden
      type="file"
      multiple
      aria-label="Choose files"
      bind:this={picker}
      onchange={() => { upload(picker.files); picker.value = ''; }}
    />
    <button
      class="action border border-edge !px-2.5 text-ink sm:!px-3.5"
      disabled={creating}
      title="Upload files now (up to {formatSize(status.maxUploadBytes)} each)"
      aria-label="Upload files"
      onclick={() => picker.click()}
    >
      <Paperclip size={17} />
      <span class="hidden sm:inline">Upload files</span>
    </button>
    <label class="select !px-2 text-[13px] sm:!px-3 sm:text-sm">
      <Clock3 size={16} />
      <span><span class="hidden sm:inline">Expires in&nbsp;</span>{label}</span>
      <ChevronDown size={15} />
      <select
        aria-label="Expires in"
        disabled={creating}
        value={retention}
        onchange={(event) => (selected = event.currentTarget.value)}
      >
        {#each options as option}
          <option value={option.value}>{option.label}</option>
        {/each}
      </select>
    </label>
    <button
      class="primary ml-auto !px-4 sm:!px-5"
      aria-label="Save"
      title="Save (⌘ Enter or Ctrl Enter)"
      disabled={!draft.canSave}
      onclick={submit}
    >
      {creating ? 'Saving…' : 'Save'}
      <CornerDownLeft size={16} class="hidden opacity-80 sm:block" />
    </button>
  </div>
</section>

<style>
  section { transition: box-shadow .15s, border-color .15s; }
  section:has(textarea:focus) {
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--tint), var(--shadow);
  }
  .dragging > :global(*) { pointer-events: none; }
</style>
