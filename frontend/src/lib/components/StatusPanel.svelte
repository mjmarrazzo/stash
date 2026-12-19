<script lang="ts">
  import type { RuntimeStatus } from '$lib/types';
  import { formatSize, prettyDuration } from '$lib/format';

  let { status, authRequired, live }: { status: RuntimeStatus; authRequired: boolean; live: boolean } = $props();
</script>

<dl class="divide-y divide-edge">
  <div><dt>Updates</dt><dd>{live ? 'Live' : 'Every 30 seconds'}</dd></div>
  <div><dt>Active entries</dt><dd>{status.activeEntries}</dd></div>
  <div><dt>Default expiry</dt><dd>{prettyDuration(status.defaultRetention)}</dd></div>
  <div><dt>Maximum expiry</dt><dd>{prettyDuration(status.maxRetention)}</dd></div>
  <div><dt>Upload limit</dt><dd>{formatSize(status.maxUploadBytes)}</dd></div>
  <div><dt>Share links</dt><dd>{status.shareLinksEnabled ? 'Enabled' : 'Disabled'}</dd></div>
  <div><dt>Passphrase</dt><dd>{authRequired ? 'Required' : 'Off'}</dd></div>
  <div><dt>Thumbnail size</dt><dd>{status.thumbnailMaxDimension} px</dd></div>
  <div>
    <dt>Last cleanup</dt>
    <dd>{status.lastCleanupRunAt ? new Date(status.lastCleanupRunAt).toLocaleString() : 'Never'}</dd>
  </div>
  <div><dt>Entries removed</dt><dd>{status.lastCleanupDeleted}</dd></div>
</dl>

<style>
  div { display: flex; justify-content: space-between; gap: .75rem; padding: .625rem 0; }
  dt { color: var(--sub); }
  dd { text-align: right; font-weight: 500; }
</style>
