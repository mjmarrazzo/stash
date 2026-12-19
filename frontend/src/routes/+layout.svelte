<script lang="ts">
  import '@fontsource-variable/geist';
  import '../app.css';
  import { onMount } from 'svelte';
  import { initTheme } from '$lib/theme';

  let { children } = $props();

  onMount(() => {
    initTheme();
  });
</script>

{@render children()}
