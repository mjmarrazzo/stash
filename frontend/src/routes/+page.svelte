<script lang="ts">
  import { onMount } from 'svelte';
  import { RefreshCw, Sun, Moon, X } from 'lucide-svelte';
  import { isDark, toggleTheme } from '$lib/theme';
  import { kindTag, formatSize } from '$lib/format';
  import AuthGate from '$lib/components/AuthGate.svelte';
  import Composer from '$lib/components/Composer.svelte';
  import EntryList from '$lib/components/EntryList.svelte';
  import QRModal from '$lib/components/QRModal.svelte';
  import SearchFilterBar from '$lib/components/SearchFilterBar.svelte';
  import StatusPanel from '$lib/components/StatusPanel.svelte';
  import {
    ApiError,
    clearEntries,
    createShare,
    createTextEntry,
    deleteEntry,
    listEntries,
    login,
    runtimeStatus,
    sessionStatus,
    uploadEntry
  } from '$lib/api';
  import type { Entry, RuntimeStatus, SessionStatus } from '$lib/types';

  let entries = $state<Entry[]>([]);
  let status = $state<RuntimeStatus | null>(null);
  let session = $state<SessionStatus | null>(null);
  let loading = $state(true);
  let creating = $state(false);
  let authError = $state('');
  let toast = $state('');
  let q = $state('');
  let type = $state('');
  let sort = $state('newest');
  let qrOpen = $state(false);
  let qrValue = $state('');
  let qrTitle = $state('');
  let preview = $state<Entry | null>(null);

  // Server returns newest-first; 'expiring' and 'largest' are applied client-side
  // (the backend only supports created_at ordering).
  let displayEntries = $derived.by(() => {
    const list = [...entries];
    if (sort === 'expiring') {
      list.sort((a, b) => new Date(a.expiresAt).getTime() - new Date(b.expiresAt).getTime());
    } else if (sort === 'largest') {
      list.sort((a, b) => b.sizeBytes - a.sizeBytes);
    }
    return list;
  });

  $effect(() => {
    if (!toast) return;
    const handle = setTimeout(() => (toast = ''), 3000);
    return () => clearTimeout(handle);
  });

  onMount(async () => {
    await boot();
  });

  async function boot() {
    loading = true;
    try {
      session = await sessionStatus();
      if (!session.authRequired || session.authenticated) {
        await refresh();
      }
    } finally {
      loading = false;
    }
  }

  async function refresh() {
    [entries, status] = await Promise.all([
      listEntries({ type, q, sort: 'created_desc', limit: 50 }),
      runtimeStatus().catch(() => null)
    ]);
  }

  async function signIn(secret: string) {
    authError = '';
    try {
      session = await login(secret);
      await refresh();
    } catch (error) {
      authError = error instanceof ApiError ? error.message : 'Sign in failed';
    }
  }

  async function saveText(body: string, retention: string, share: boolean) {
    creating = true;
    try {
      await createTextEntry({ body, retention, share });
      toast = 'Saved';
      await refresh();
    } catch (error) {
      toast = error instanceof Error ? error.message : 'Save failed';
    } finally {
      creating = false;
    }
  }

  async function uploadFiles(files: FileList | File[], retention: string, share: boolean) {
    creating = true;
    try {
      for (const file of Array.from(files)) {
        await uploadEntry(file, retention, share);
      }
      toast = 'Uploaded';
      await refresh();
    } catch (error) {
      toast = error instanceof Error ? error.message : 'Upload failed';
    } finally {
      creating = false;
    }
  }

  async function copyEntry(entry: Entry) {
    const value = entry.type === 'url' ? entry.url : entry.body;
    if (!value) return;
    try {
      await navigator.clipboard.writeText(value);
      toast = 'Copied';
    } catch {
      toast = 'Copy failed';
    }
  }

  async function removeEntry(entry: Entry) {
    await deleteEntry(entry.id);
    toast = 'Deleted';
    await refresh();
  }

  async function clearAll() {
    const result = await clearEntries();
    toast = `Cleared ${result.deleted}`;
    await refresh();
  }

  async function showShare(entry: Entry) {
    const share = await createShare(entry.id);
    qrValue = share.shareUrl;
    qrTitle = entry.title;
    qrOpen = true;
  }

  async function updateFilters(next: { q: string; type: string; sort: string }) {
    q = next.q;
    type = next.type;
    sort = next.sort;
    await refresh();
  }
</script>

{#if session?.authRequired && !session.authenticated}
  <AuthGate loading={loading} error={authError} onsubmit={signIn} />
{:else}
  <main class="mx-auto w-full max-w-[1120px] px-4 pb-48 pt-6 sm:px-7 lg:pb-12 lg:pt-9">
    <header class="flex items-start justify-between gap-3 pb-5">
      <div>
        <h1 class="text-title text-ink sm:text-display">Stash</h1>
        <p class="mt-0.5 text-caption text-ink-sub">Temporary handoff for text, links, images, and small files.</p>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <button
          class="focus-ring rounded-btn border border-edge bg-surface p-2 text-ink-sub hover:border-edge-strong hover:text-ink"
          onclick={toggleTheme}
          aria-label="Toggle theme"
        >
          {#if $isDark}<Sun size={16} />{:else}<Moon size={16} />{/if}
        </button>
        <button
          class="focus-ring inline-flex items-center gap-2 rounded-btn border border-edge bg-surface px-3 py-2 text-caption font-medium text-ink-sub hover:border-edge-strong hover:text-ink"
          onclick={refresh}
        >
          <RefreshCw size={15} />
          <span class="hidden sm:inline">Refresh</span>
        </button>
      </div>
    </header>

    <div class="lg:grid lg:grid-cols-[1fr_272px] lg:items-start lg:gap-5">
      <!-- left column: composer (sticky bottom dock on mobile, in-flow on desktop) + filters + list -->
      <div class="min-w-0">
        <div
          class="fixed inset-x-0 bottom-0 z-30 border-t border-edge bg-surface px-4 pb-9 pt-2.5 shadow-pop lg:static lg:border-0 lg:bg-transparent lg:p-0 lg:shadow-none"
        >
          <div class="mx-auto max-w-[1120px] lg:max-w-none">
            <Composer {creating} presets={status?.retentionPresets} defaultRetention={status?.defaultRetention} oncreate={saveText} onupload={uploadFiles} onclear={clearAll} />
          </div>
        </div>

        <SearchFilterBar {q} {type} {sort} onchange={updateFilters} />
        <EntryList entries={displayEntries} {loading} oncopy={copyEntry} ondelete={removeEntry} onshare={showShare} onpreview={(entry) => (preview = entry)} />
      </div>

      <aside class="hidden lg:block">
        <StatusPanel {status} authRequired={session?.authRequired ?? false} />
      </aside>
    </div>
  </main>

  {#if toast}
    <div
      class="fixed bottom-44 left-1/2 z-[60] -translate-x-1/2 animate-toastIn rounded-[9px] bg-ink px-3.5 py-2.5 text-caption font-medium text-page shadow-modal sm:bottom-6 lg:left-auto lg:right-6 lg:translate-x-0"
      role="status"
    >{toast}</div>
  {/if}

  <QRModal open={qrOpen} value={qrValue} title={qrTitle} onclose={() => (qrOpen = false)} />

  {#if preview}
    <button class="fixed inset-0 z-40 animate-fadeIn bg-black/50" aria-label="Close preview" onclick={() => (preview = null)}></button>
    <div
      class="fixed inset-x-0 bottom-0 z-50 flex max-h-[78%] animate-sheetIn flex-col rounded-t-[20px] bg-surface shadow-modal sm:inset-x-auto sm:bottom-auto sm:left-1/2 sm:top-1/2 sm:max-h-[90vh] sm:w-[560px] sm:max-w-[94vw] sm:-translate-x-1/2 sm:-translate-y-1/2 sm:animate-modalIn sm:rounded-card"
      role="dialog"
      aria-modal="true"
    >
      <div class="mx-auto mt-2.5 h-1 w-9 shrink-0 rounded-full bg-edge-strong sm:hidden"></div>
      <div class="flex shrink-0 items-center justify-between gap-3 border-b border-edge px-5 py-3.5">
        <div class="flex min-w-0 items-center gap-2.5">
          <span class="font-mono text-tag uppercase text-accent">{kindTag(preview.type)}</span>
          <h2 class="truncate text-label text-ink">{preview.title}</h2>
        </div>
        <button class="focus-ring -mr-1 rounded-btn p-1 text-ink-sub hover:text-ink" onclick={() => (preview = null)} aria-label="Close preview">
          <X size={18} />
        </button>
      </div>

      <div class="min-h-0 flex-1 overflow-auto px-5 py-4">
        {#if preview.type === 'image'}
          <img src={preview.contentUrl} alt={preview.title} class="mx-auto max-h-[60vh] w-auto rounded-field border border-edge object-contain" />
        {:else if preview.type === 'url' && preview.url}
          <a class="block break-all font-mono text-[12.5px] leading-relaxed text-accent" href={preview.url} target="_blank" rel="noreferrer">{preview.url}</a>
        {:else if preview.body}
          <pre class="max-h-[50vh] overflow-auto whitespace-pre-wrap rounded-field border border-edge bg-surface-2 p-3 font-mono text-[12px] text-ink">{preview.body}</pre>
        {:else}
          <div class="flex items-center gap-3 rounded-field border border-edge bg-surface-2 p-3">
            <span class="font-mono text-tag uppercase text-ink-sub">{kindTag(preview.type)}</span>
            <span class="truncate text-caption text-ink">{preview.filename ?? preview.title}</span>
            <span class="ml-auto font-mono text-meta text-ink-faint">{formatSize(preview.sizeBytes)}</span>
          </div>
        {/if}
      </div>

      <div class="flex shrink-0 items-center gap-4 border-t border-edge px-5 py-3 font-mono text-tag">
        {#if preview.type === 'text' || preview.type === 'url'}
          <button type="button" class="text-accent hover:opacity-80" onclick={() => copyEntry(preview!)}>COPY</button>
        {/if}
        {#if preview.type === 'image' || preview.type === 'file'}
          <a class="text-ink-sub hover:text-ink" href={preview.contentUrl}>DOWNLOAD</a>
        {/if}
        <button type="button" class="text-ink-sub hover:text-ink" onclick={() => { showShare(preview!); preview = null; }}>QR</button>
        <button type="button" class="ml-auto text-ink-sub hover:text-danger" onclick={() => { removeEntry(preview!); preview = null; }}>DEL</button>
      </div>
    </div>
  {/if}
{/if}
