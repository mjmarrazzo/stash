<script lang="ts">
  let { loading = false, error = '', onsubmit }: { loading?: boolean; error?: string; onsubmit: (secret: string) => void } = $props();
  let secret = $state('');

  function submit() {
    onsubmit(secret);
  }
</script>

<div class="flex min-h-screen w-full items-center justify-center bg-page px-5">
  <div class="w-[340px] rounded-[14px] border border-edge bg-surface p-6 shadow-modal">
    <div class="mb-4 h-3 w-3 rounded-[3px] bg-accent"></div>
    <h1 class="text-display text-ink">Stash is locked</h1>
    <p class="mt-1 text-caption text-ink-sub">Enter the passphrase to unlock this stash.</p>

    <form class="mt-5 space-y-3" onsubmit={(event) => { event.preventDefault(); submit(); }}>
      <input
        id="secret"
        bind:value={secret}
        type="password"
        autocomplete="current-password"
        placeholder="Passphrase"
        aria-label="Passphrase"
        class="focus-ring w-full rounded-field border border-edge bg-surface px-3 py-2.5 text-body text-ink placeholder:text-ink-faint"
      />
      {#if error}
        <p class="text-caption text-danger">{error}</p>
      {/if}
      <button
        type="submit"
        disabled={loading}
        class="focus-ring w-full rounded-btn bg-accent px-3 py-2.5 text-label font-semibold text-accent-ink transition disabled:cursor-not-allowed disabled:opacity-60 dark:shadow-glow"
      >{loading ? 'Unlocking…' : 'Unlock'}</button>
    </form>

    <p class="mt-5 font-mono text-tag text-ink-faint">AUTH_PASSPHRASE · config.yaml</p>
  </div>
</div>
