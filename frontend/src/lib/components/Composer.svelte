<script lang="ts">
  import { prettyDuration } from '$lib/format';

  let {
    creating = false,
    compact = false,
    presets = ['10m', '1h', '24h', '168h'],
    defaultRetention = '',
    uploadName = '',
    uploadPct = null,
    oncreate,
    onupload,
    onclear
  }: {
    creating?: boolean;
    compact?: boolean;
    presets?: string[];
    defaultRetention?: string;
    uploadName?: string;
    uploadPct?: number | null;
    oncreate: (body: string, retention: string, share: boolean) => void;
    onupload: (files: FileList | File[], retention: string, share: boolean) => void;
    onclear: () => void;
  } = $props();

  let body = $state('');
  let retention = $state('');
  let share = $state(false);
  let dragging = $state(false);

  // Keep the selected TTL aligned with the server's presets (default to defaultRetention, else mid/first).
  $effect(() => {
    if (presets.length && !presets.includes(retention)) {
      retention = presets.includes(defaultRetention) ? defaultRetention : presets[Math.min(2, presets.length - 1)];
    }
  });

  const ttlLabel = (k: string) => prettyDuration(k).toUpperCase();

  function submit() {
    const value = body.trim();
    if (!value) return;
    oncreate(value, retention, share);
    body = '';
  }

  function handleFiles(files: FileList | null) {
    if (!files || files.length === 0) return;
    onupload(files, retention, share);
  }

  function onPaste(event: ClipboardEvent) {
    const files = event.clipboardData?.files;
    if (files && files.length > 0) {
      event.preventDefault();
      handleFiles(files);
    }
  }
</script>

<section
  aria-label="Create entry"
  class="rounded-card border bg-surface p-4 shadow-card transition-colors {dragging
    ? 'border-accent ring-2 ring-accent/20'
    : 'border-edge'}"
  ondragenter={(event) => { event.preventDefault(); dragging = true; }}
  ondragover={(event) => event.preventDefault()}
  ondragleave={() => (dragging = false)}
  ondrop={(event) => {
    event.preventDefault();
    dragging = false;
    handleFiles(event.dataTransfer?.files ?? null);
  }}
>
  {#if uploadPct !== null}
    <div class="mb-2.5">
      <div class="mb-1.5 flex justify-between font-mono text-meta text-ink-sub">
        <span class="truncate">{uploadName}</span>
        <span>{uploadPct}%</span>
      </div>
      <div class="h-1 overflow-hidden rounded-full bg-surface-2">
        <div class="h-full rounded-full bg-accent transition-[width] duration-150" style="width:{uploadPct}%"></div>
      </div>
    </div>
  {/if}

  <div class="relative">
    <textarea
      bind:value={body}
      onpaste={onPaste}
      rows={compact ? 2 : 3}
      aria-label="New stash"
      class="block w-full resize-none border-0 bg-transparent p-0 text-body text-ink outline-none placeholder:text-transparent"
    ></textarea>
    {#if body.length === 0}
      <div class="pointer-events-none absolute inset-0 flex items-start text-body text-ink-faint">
        <span class="mr-0.5 animate-blink text-accent">▍</span><span>paste to stash</span>
      </div>
    {/if}
  </div>

  <div class="mt-3 flex flex-wrap items-center gap-2">
    <kbd
      class="hidden rounded-tag border border-edge bg-surface-2 px-1.5 py-0.5 font-mono text-tag text-ink-sub sm:inline-block"
    >⌘V</kbd>

    <label class="cursor-pointer font-mono text-tag text-ink-sub underline decoration-edge-strong underline-offset-2 hover:text-ink">
      browse files
      <input class="sr-only" type="file" multiple onchange={(event) => handleFiles(event.currentTarget.files)} />
    </label>

    <div class="ml-auto flex items-center gap-2">
      <div class="flex items-center gap-1" role="group" aria-label="Retention">
        {#each presets as preset (preset)}
          <button
            type="button"
            onclick={() => (retention = preset)}
            aria-pressed={retention === preset}
            class="rounded-tag border px-2 py-1 font-mono text-tag transition-colors {retention === preset
              ? 'border-accent bg-accent-soft text-accent'
              : 'border-edge text-ink-sub hover:border-edge-strong'}"
          >{ttlLabel(preset)}</button>
        {/each}
      </div>

      <button
        type="button"
        onclick={() => (share = !share)}
        aria-pressed={share}
        title="Create a shareable link"
        class="rounded-tag border px-2 py-1 font-mono text-tag transition-colors {share
          ? 'border-accent bg-accent-soft text-accent'
          : 'border-edge text-ink-sub hover:border-edge-strong'}"
      >SHARE</button>

      <button
        type="button"
        onclick={submit}
        disabled={creating || !body.trim()}
        class="focus-ring rounded-btn bg-accent px-4 py-1.5 text-label font-semibold text-accent-ink transition disabled:cursor-not-allowed disabled:opacity-50 dark:shadow-glow"
      >Save</button>
    </div>
  </div>

  {#if !compact && body.length > 0}
    <button
      type="button"
      onclick={() => { body = ''; onclear(); }}
      class="mt-2 font-mono text-tag text-ink-faint underline underline-offset-2 hover:text-ink-sub"
    >clear</button>
  {/if}
</section>
