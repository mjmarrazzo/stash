<script lang="ts">
  import mark from '$lib/mark.svg';

  let { loading, error, onsubmit }: {
    loading: boolean;
    error: string;
    onsubmit: (secret: string) => void;
  } = $props();
  let secret = $state('');
</script>

<main class="grid min-h-dvh place-items-center p-5">
  <form
    class="panel w-full max-w-sm space-y-4 p-7"
    onsubmit={(event) => { event.preventDefault(); onsubmit(secret); }}
  >
    <img src={mark} alt="" width="38" height="38" />
    <h1 class="text-2xl font-semibold tracking-tight">Stash is locked</h1>
    <label class="block font-medium">
      Passphrase
      <input
        bind:value={secret}
        type="password"
        autocomplete="current-password"
        required
        class="field mt-1.5 h-11 w-full text-base text-ink"
      />
    </label>
    {#if error}<p role="alert" class="text-danger">{error}</p>{/if}
    <button type="submit" disabled={loading} class="primary w-full">{loading ? 'Unlocking…' : 'Unlock'}</button>
  </form>
</main>
