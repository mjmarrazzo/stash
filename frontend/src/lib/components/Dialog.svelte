<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import { X } from '@lucide/svelte';

  let { title, onclose, children, wide = false }: {
    title: string;
    onclose: () => void;
    children: Snippet;
    wide?: boolean;
  } = $props();

  let dialog: HTMLDialogElement;

  function dismiss() {
    // Restore focus before unmounting. A queued close event can dismiss the next dialog.
    dialog.close();
    onclose();
  }

  onMount(() => {
    dialog.showModal();
  });
</script>

<dialog
  bind:this={dialog}
  aria-label={title}
  class="m-auto w-[calc(100%-2rem)] rounded-2xl bg-surface p-0 text-ink shadow-2xl"
  class:max-w-xl={wide}
  class:max-w-sm={!wide}
  oncancel={(event) => { event.preventDefault(); dismiss(); }}
  onpointerdown={(event) => { if (event.target === dialog) dismiss(); }}
>
  <div class="p-5 sm:p-6">
    <div class="mb-4 flex items-center justify-between gap-3">
      <h2 class="min-w-0 truncate text-lg font-semibold tracking-tight">{title}</h2>
      <button type="button" class="icon -my-2 -mr-2" aria-label="Close" onclick={dismiss}><X size={20} /></button>
    </div>
    {@render children()}
  </div>
</dialog>

<style>
  dialog {
    max-height: calc(100dvh - 2rem);
  }
  dialog::backdrop { background: rgb(17 14 43 / 42%); }
  dialog[open], dialog[open]::backdrop { animation: fade-in .14s ease-out; }
  @keyframes fade-in { from { opacity: 0; } to { opacity: 1; } }
</style>
