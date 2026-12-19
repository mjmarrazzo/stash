<script lang="ts">
  import { copyText } from '$lib/clipboard';
  import { onMount } from 'svelte';
  import { ChevronDown, Moon, RefreshCw, Sun } from '@lucide/svelte';
  import { isDark, toggleTheme } from '$lib/theme';
  import { orderEntries, type Sort } from '$lib/stash';
  import { watchEntries } from '$lib/events';
  import { markShared, shouldPoll, syncLabel, updatedModal, type Modal } from '$lib/live';
  import mark from '$lib/mark.svg';
  import AuthGate from '$lib/components/AuthGate.svelte';
  import Composer from '$lib/components/Composer.svelte';
  import Dialog from '$lib/components/Dialog.svelte';
  import EntryList from '$lib/components/EntryList.svelte';
  import Preview from '$lib/components/Preview.svelte';
  import QRModal from '$lib/components/QRModal.svelte';
  import SearchFilterBar from '$lib/components/SearchFilterBar.svelte';
  import StatusPanel from '$lib/components/StatusPanel.svelte';
  import {
    ApiError, clearEntries, createTextEntry, deleteEntry, listEntries,
    login, runtimeStatus, sessionStatus, uploadEntry
  } from '$lib/api';
  import type { Entry, RuntimeStatus, SessionStatus } from '$lib/types';

  let entries = $state<Entry[]>([]);
  let status = $state<RuntimeStatus>();
  let session = $state<SessionStatus>();
  let modal = $state<Modal<Entry>>();
  let authError = $state('');
  let loadError = $state('');
  let toast = $state('');
  let signingIn = $state(false);
  let refreshing = $state(false);
  let creating = $state(false);
  let clearing = $state(false);
  let q = $state('');
  let type = $state('');
  let sort = $state<Sort>('newest');
  let now = $state(Date.now());
  let revision = 0;
  let scheduled: ReturnType<typeof setTimeout>;
  let live = $state(false);
  const sync = $derived(syncLabel(live, loadError));
  const unlocked = $derived(session && (!session.authRequired || session.authenticated));
  const displayEntries = $derived(orderEntries(entries, sort));
  const share = $derived(status?.shareLinksEnabled ? showShare : undefined);

  $effect(() => {
    if (!toast) return;
    const handle = setTimeout(() => (toast = ''), 3000);
    return () => clearTimeout(handle);
  });

  $effect(() => {
    if (!unlocked) return;
    return watchEntries(scheduleRefresh, (connected) => (live = connected));
  });

  $effect(() => {
    if (!unlocked) return;
    scheduleRefresh(q, type);
    return () => clearTimeout(scheduled);
  });

  // A local write and its broadcast normally arrive together.
  function scheduleRefresh(query = q, kind = type) {
    clearTimeout(scheduled);
    scheduled = setTimeout(() => refresh(query, kind), query ? 150 : 40);
  }

  onMount(() => {
    boot();
    const handle = setInterval(() => {
      now = Date.now();
      if (shouldPoll(live, loadError)) syncVisible();
    }, 30_000);
    return () => clearInterval(handle);
  });

  async function boot() {
    loadError = '';
    try {
      session = await sessionStatus();
    } catch {
      loadError = 'Could not connect to Stash.';
    }
  }

  function syncVisible() {
    if (unlocked && !document.hidden && !refreshing) refresh();
  }

  async function refresh(query = q, kind = type) {
    const request = ++revision;
    refreshing = true;
    try {
      const [list, info] = await Promise.all([
        listEntries({ type: kind, q: query, limit: 50 }),
        runtimeStatus()
      ]);
      if (request !== revision || query !== q || kind !== type) return;
      entries = list;
      modal = updatedModal(modal, list);
      status = info;
      now = Date.now();
      loadError = '';
    } catch (error) {
      if (request !== revision) return;
      if (error instanceof ApiError && error.status === 401) {
        modal = undefined;
        status = undefined;
        session = { authRequired: true, authenticated: false };
      } else {
        loadError = 'Could not refresh entries.';
      }
    } finally {
      if (request === revision) refreshing = false;
    }
  }

  async function signIn(secret: string) {
    authError = '';
    signingIn = true;
    try {
      session = await login(secret);
    } catch (error) {
      authError = error instanceof ApiError && error.status === 401
        ? 'Incorrect passphrase. Try again.'
        : 'Could not unlock Stash. Try again.';
    } finally {
      signingIn = false;
    }
  }

  function resetFilters() {
    q = '';
    type = '';
  }

  function afterSave() {
    resetFilters();
    scheduleRefresh();
    sort = 'newest';
  }

  async function saveText(body: string, retention: string) {
    creating = true;
    try {
      await createTextEntry({ body, retention, share: false });
      toast = 'Saved';
      afterSave();
      return true;
    } catch (error) {
      toast = error instanceof ApiError ? error.message : 'Could not save. Try again.';
      return false;
    } finally {
      creating = false;
    }
  }

  async function uploadFiles(files: File[], retention: string) {
    creating = true;
    try {
      for (const file of files) await uploadEntry(file, retention, false);
      toast = 'Uploaded';
    } catch (error) {
      toast = error instanceof ApiError ? error.message : 'Upload failed. Try again.';
    } finally {
      creating = false;
      afterSave();
    }
  }

  async function copyEntry(value: string) {
    try {
      await copyText(value);
      toast = 'Copied';
    } catch {
      toast = 'Clipboard unavailable. Select the text in the preview to copy it.';
    }
  }

  function close() {
    modal = undefined;
    toast = '';
  }

  async function removeEntry(entry: Entry) {
    close();
    try {
      await deleteEntry(entry.id);
      toast = 'Deleted';
    } catch {
      toast = 'Could not delete entry.';
    }
    scheduleRefresh();
  }

  async function clearAll() {
    clearing = true;
    try {
      const result = await clearEntries();
      close();
      toast = `Cleared ${result.deleted}`;
    } catch {
      close();
      toast = 'Could not clear entries.';
    } finally {
      clearing = false;
    }
    scheduleRefresh();
  }

  function shared(id: string) {
    // A quick reopen must see the replacement warning even before the next snapshot.
    revision++;
    entries = markShared(entries, id);
    scheduleRefresh();
  }

  function showShare(entry: Entry) {
    modal = { kind: 'qr', entry };
  }
</script>

<svelte:head><link rel="icon" href={mark} /></svelte:head>
<svelte:window onfocus={syncVisible} ononline={syncVisible} />

{#if session && !unlocked}
  <AuthGate loading={signingIn} error={authError} onsubmit={signIn} />
{:else}
  <main class="mx-auto w-full max-w-[960px] px-4 pb-14 pt-5 sm:px-8 sm:pt-10">
    <header class="mb-6 flex items-center gap-1 sm:mb-8 sm:gap-2">
      <h1 class="mr-auto flex items-center gap-2 text-[26px] font-bold tracking-[-.045em] sm:gap-2.5 sm:text-[30px]">
        <img src={mark} alt="" class="w-8 sm:w-9" />Stash
      </h1>
      {#if status}
        <button
          class="action !px-2 text-[13px]"
          title="Server status"
          aria-label="Server status"
          onclick={() => (modal = { kind: 'status' })}
        >
          <span class="size-2 rounded-full {loadError ? 'bg-danger' : live ? 'bg-emerald-500' : 'bg-warn'}"></span>
          <span class="max-[359px]:hidden">{sync}</span>
          <ChevronDown size={14} />
        </button>
        <span class="mx-0.5 h-5 w-px bg-edge sm:mx-1"></span>
        <button class="icon" aria-label="Refresh" title="Refresh" disabled={refreshing} onclick={() => refresh()}>
          <RefreshCw size={18} class={refreshing ? 'animate-spin' : ''} />
        </button>
      {/if}
      <button class="icon" aria-label="Toggle theme" title="Toggle theme" onclick={toggleTheme}>
        {#if $isDark}<Sun size={20} />{:else}<Moon size={20} />{/if}
      </button>
    </header>

    {#if loadError}
      <div role="alert" class="panel mb-4 flex items-center justify-between gap-2 px-4 py-2">
        {loadError}
        <button class="action text-accent" onclick={() => unlocked ? refresh() : boot()}>Retry</button>
      </div>
    {/if}
    {#if status}
      <Composer {creating} {status} oncreate={saveText} onupload={uploadFiles} />
      <SearchFilterBar bind:q bind:type bind:sort count={status.activeEntries} onclear={() => (modal = { kind: 'clear' })} />
      <EntryList
        entries={displayEntries}
        {now}
        filtered={!!q || !!type}
        onreset={resetFilters}
        oncopy={copyEntry}
        ondelete={removeEntry}
        onshare={share}
        onpreview={(entry) => { toast = ''; modal = { kind: 'preview', entry }; }}
      />
    {:else if !loadError}
      <div class="panel h-44 animate-pulse" role="status" aria-label="Loading stash"></div>
    {/if}
  </main>

  {#if modal?.kind === 'status' && status}
    <Dialog title="Server status" onclose={close}>
      <StatusPanel {status} {live} authRequired={!!session?.authRequired} />
    </Dialog>
  {:else if modal?.kind === 'clear'}
    <Dialog title="Clear all entries?" onclose={close}>
      <p class="text-sub">This permanently deletes every active entry for everyone using this stash.</p>
      <div class="mt-6 flex justify-end gap-2">
        <button class="action" onclick={close}>Cancel</button>
        <button class="primary !bg-[#ba2946]" disabled={clearing} onclick={clearAll}>Clear all</button>
      </div>
    </Dialog>
  {:else if modal?.kind === 'qr'}
    <QRModal entry={modal.entry} onclose={close} onshared={shared} />
  {:else if modal?.kind === 'preview'}
    <Preview entry={modal.entry} feedback={toast} onclose={close} oncopy={copyEntry} onshare={share} ondelete={removeEntry} />
  {/if}
  {#if toast && !modal}
    <div class="feedback" role="status">{toast}</div>
  {/if}
{/if}
